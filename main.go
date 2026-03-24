package main

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"
)

func main() {
	logInfo("=== Gateway Golang Dimulai ===")
	logInfo("Client Callback Port: 4669")
	logInfo("Gateway Port (request + callback): 19000")
	logInfo("Target Port: 9000")

	initCache()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		logInfo("=== Gateway dihentikan ===")
		os.Exit(0)
	}()

	startGatewayServer()
}

func startGatewayServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/hot", handleClientRequest)
	mux.HandleFunc("/kaget", handleClientRequest)
	mux.HandleFunc("/super", handleClientRequest)
	mux.HandleFunc("/jajan", handleClientRequest)
	mux.HandleFunc("/check", handleClientRequest)
	mux.HandleFunc("/transaksi", handleClientRequest)
	mux.HandleFunc("/tarnsaksi", handleClientRequest)
	mux.HandleFunc("/callback", handleTargetCallback)

	logInfo("Gateway listening pada localhost:19000")
	if err := http.ListenAndServe(":19000", mux); err != nil {
		logInfo("Error starting gateway server: %v", err)
		os.Exit(1)
	}
}

func handleClientRequest(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			idtrx := r.URL.Query().Get("idtrx")
			failAndRestart(r.URL.Path, idtrx, fmt.Errorf("panic handle request: %v", rec))
		}
	}()

	// Jika endpoint path utama dipakai sebagai callback Target, proses sebagai callback.
	if r.URL.Query().Get("response") != "" || (r.URL.RawQuery != "" && r.URL.Query().Get("idtrx") == "" && r.URL.Query().Get("tujuan") == "") {
		handleTargetCallback(w, r)
		return
	}

	ctx := &RequestContext{
		Path:           r.URL.Path,
		Kategori:       r.URL.Query().Get("kategori"),
		Tujuan:         r.URL.Query().Get("tujuan"),
		IdTrx:          r.URL.Query().Get("idtrx"),
		IdProduk:       r.URL.Query().Get("idproduk"),
		ClientCallback: r.URL.Path,
		StartTime:      time.Now(),
	}

	if !validateRequest(ctx) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("Invalid path or parameters"))
		logInfo("Request invalid: path=%s kategori=%s tujuan=%s idtrx=%s", ctx.Path, ctx.Kategori, ctx.Tujuan, ctx.IdTrx)
		return
	}

	logInfo("Menerima request Client: path=%s kategori=%s tujuan=%s idtrx=%s", ctx.Path, ctx.Kategori, ctx.Tujuan, ctx.IdTrx)

	if isCacheable(ctx.Path) {
		cached := getCacheByPath(ctx.Path)
		if cached != "" {
			response := replaceCacheIdTrx(cached, ctx.IdTrx)
			go sendCallbackToClient(ctx.ClientCallback, response, ctx.IdTrx)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("OK"))
			logInfo("Done untuk idtrx=%s (dari cache path=%s)", ctx.IdTrx, ctx.Path)
			return
		}
		logInfo("Cache kosong untuk path=%s, lanjut proses standar", ctx.Path)
	}

	ctx.RewrittenURL = rewritePath(ctx)
	if ctx.RewrittenURL == "" {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("Invalid path or parameters"))
		logInfo("Rewrite gagal untuk idtrx=%s", ctx.IdTrx)
		return
	}

	logInfo("Rewrite path: %s -> %s (idtrx=%s)", ctx.Path, ctx.RewrittenURL, ctx.IdTrx)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))

	go processStandardRequest(ctx)
}

func handleTargetCallback(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			failAndRestart("/callback", "", fmt.Errorf("panic callback: %v", rec))
		}
	}()

	callback := extractCallbackPayload(r)
	if callback == "" {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("callback kosong"))
		logInfo("Callback kosong dari Target")
		return
	}

	logInfo("Callback diterima dari Target: %s", callback)
	deliverCallbackFromTarget(callback)

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

func validateRequest(ctx *RequestContext) bool {
	if ctx.IdTrx == "" || ctx.Tujuan == "" {
		return false
	}

	switch ctx.Path {
	case "/hot", "/kaget", "/super", "/jajan":
		return true
	case "/check", "/transaksi", "/tarnsaksi":
		return ctx.Kategori == "simpati" || ctx.Kategori == "byu"
	default:
		return false
	}
}

func extractCallbackPayload(r *http.Request) string {
	if resp := r.URL.Query().Get("response"); resp != "" {
		return resp
	}

	if r.URL.RawQuery != "" {
		if unescaped, err := url.QueryUnescape(r.URL.RawQuery); err == nil {
			return unescaped
		}
		return r.URL.RawQuery
	}

	if r.URL.Path != "/callback" && strings.HasPrefix(r.URL.Path, "/callback") {
		raw := strings.TrimPrefix(r.URL.Path, "/callback")
		raw = strings.TrimPrefix(raw, "/")
		raw = strings.TrimPrefix(raw, "&")
		if unescaped, err := url.QueryUnescape(raw); err == nil {
			return unescaped
		}
		return raw
	}

	return ""
}

func extractIdTrx(response string) string {
	re := regexp.MustCompile(`R\*(\S+)`)
	matches := re.FindStringSubmatch(response)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

func failAndRestart(clientPath, idtrx string, err error) {
	logInfo("Gateway mengalami error: %v", err)
	if idtrx != "" {
		msg := fmt.Sprintf("kirim ulang request untuk idtrx=%s", idtrx)
		sendCallbackToClient(clientPath, msg, idtrx)
	}
	logInfo("Gateway akan restart (exit 1)")
	os.Exit(1)
}
