package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

var (
	pendingRequests = make(map[string]*PendingRequest)
	pendingMutex    sync.RWMutex
	queueMutex      sync.Mutex
	httpClient      = &http.Client{Timeout: 15 * time.Second}
)

func processStandardRequest(ctx *RequestContext) {
	queueMutex.Lock()
	logInfo("Memproses request standar untuk idtrx=%s (dalam antrian)", ctx.IdTrx)
	defer queueMutex.Unlock()

	forwardToTarget(ctx)
}

func forwardToTarget(ctx *RequestContext) {
	defer func() {
		if rec := recover(); rec != nil {
			failAndRestart(ctx.ClientCallback, ctx.IdTrx, fmt.Errorf("panic forward: %v", rec))
		}
	}()

	callbackChan := make(chan string, 1)
	pendingMutex.Lock()
	pendingRequests[ctx.IdTrx] = &PendingRequest{Ctx: ctx, Ch: callbackChan}
	pendingMutex.Unlock()

	logInfo("Mengirim request ke Target: %s untuk idtrx=%s", ctx.RewrittenURL, ctx.IdTrx)
	go func(idtrx, targetURL string) {
		resp, err := httpClient.Get(targetURL)
		if err != nil {
			logInfo("Error mengirim ke Target untuk idtrx=%s: %v", idtrx, err)
			return
		}
		defer resp.Body.Close()
		logInfo("Target merespon untuk idtrx=%s (diabaikan), status=%s", idtrx, resp.Status)
	}(ctx.IdTrx, ctx.RewrittenURL)

	select {
	case response := <-callbackChan:
		logInfo("Callback diterima untuk idtrx=%s", ctx.IdTrx)

		if ctx.Path == "/hot" {
			logInfo("Melakukan parser untuk /hot pada idtrx=%s", ctx.IdTrx)
			response = parseHotResponse(response)
		}

		sendCallbackToClient(ctx.ClientCallback, response, ctx.IdTrx)

		if isCacheable(ctx.Path) {
			setCacheByPath(ctx.Path, response)
			logInfo("Cache tersimpan untuk path=%s, idtrx=%s", ctx.Path, ctx.IdTrx)
		}

		logInfo("Done untuk idtrx=%s", ctx.IdTrx)
	case <-time.After(30 * time.Second):
		pendingMutex.Lock()
		delete(pendingRequests, ctx.IdTrx)
		pendingMutex.Unlock()
		logInfo("Timeout untuk idtrx=%s setelah 30 detik", ctx.IdTrx)
	}
}

func deliverCallbackFromTarget(callback string) {
	idtrx := extractIdTrx(callback)
	if idtrx == "" {
		logInfo("Callback tanpa idtrx, diabaikan")
		return
	}

	pendingMutex.RLock()
	entry, exists := pendingRequests[idtrx]
	pendingMutex.RUnlock()
	if !exists {
		logInfo("Callback idtrx=%s tidak punya pending request", idtrx)
		return
	}

	select {
	case entry.Ch <- callback:
		pendingMutex.Lock()
		delete(pendingRequests, idtrx)
		pendingMutex.Unlock()
	default:
		logInfo("Channel callback penuh untuk idtrx=%s", idtrx)
	}
}

func sendCallbackToClient(clientCallback, response, idtrx string) {
	if clientCallback == "" {
		clientCallback = "/callback"
	}

	callbackURL := fmt.Sprintf("http://localhost:4669%s?response=%s", clientCallback, url.QueryEscape(response))
	logInfo("Mengirim callback ke Client untuk idtrx=%s", idtrx)

	resp, err := httpClient.Get(callbackURL)
	if err != nil {
		logInfo("Error callback ke Client untuk idtrx=%s: %v", idtrx, err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	logInfo("Client merespon: %s untuk idtrx=%s", string(body), idtrx)
}
