package main

import (
	"encoding/json"
	"os"
	"regexp"
	"sync"
	"time"
)

var (
	cacheMutex sync.RWMutex
	cacheData  CacheData
	cacheFile  = "cache.json"
)

func initCache() {
	loadCache()
	go scheduleResetCache()
}

func loadCache() {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	data, err := os.ReadFile(cacheFile)
	if err != nil {
		cacheData = CacheData{LastReset: time.Now()}
		return
	}

	if err := json.Unmarshal(data, &cacheData); err != nil {
		logInfo("Error membaca cache: %v", err)
		cacheData = CacheData{LastReset: time.Now()}
	}
}

func saveCache() {
	cacheMutex.RLock()
	data, err := json.MarshalIndent(cacheData, "", "  ")
	cacheMutex.RUnlock()
	if err != nil {
		logInfo("Error serialisasi cache: %v", err)
		return
	}

	if err := os.WriteFile(cacheFile, data, 0644); err != nil {
		logInfo("Error menulis file cache: %v", err)
	}
}

func getCacheByPath(path string) string {
	cacheMutex.RLock()
	defer cacheMutex.RUnlock()

	switch path {
	case "/hot":
		return cacheData.Hot
	case "/kaget":
		return cacheData.Kaget
	case "/super":
		return cacheData.Super
	case "/jajan":
		return cacheData.Jajan
	default:
		return ""
	}
}

func setCacheByPath(path, response string) {
	cacheMutex.Lock()
	switch path {
	case "/hot":
		cacheData.Hot = response
	case "/kaget":
		cacheData.Kaget = response
	case "/super":
		cacheData.Super = response
	case "/jajan":
		cacheData.Jajan = response
	}
	cacheMutex.Unlock()

	go saveCache()
}

func replaceCacheIdTrx(cachedResponse, newIdTrx string) string {
	specific := regexp.MustCompile(`(Rp\.\s*0\s*R\*)\S+`)
	if specific.MatchString(cachedResponse) {
		return specific.ReplaceAllString(cachedResponse, "${1}"+newIdTrx)
	}

	generic := regexp.MustCompile(`R\*\S+`)
	return generic.ReplaceAllString(cachedResponse, "R*"+newIdTrx)
}

func scheduleResetCache() {
	for {
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day(), 23, 0, 0, 0, now.Location())
		if !now.Before(next) {
			next = next.Add(24 * time.Hour)
		}

		d := time.Until(next)
		logInfo("Cache akan direset pada: %s (dalam %v)", next.Format("2006-01-02 15:04:05"), d)
		time.Sleep(d)

		cacheMutex.Lock()
		cacheData = CacheData{LastReset: time.Now()}
		cacheMutex.Unlock()
		saveCache()
		logInfo("Cache berhasil direset pada jam 23.00")
	}
}

func isCacheable(path string) bool {
	return path == "/hot" || path == "/kaget" || path == "/super" || path == "/jajan"
}
