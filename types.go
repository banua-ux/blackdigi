package main

import "time"

type CacheData struct {
	Hot       string    `json:"hot"`
	Kaget     string    `json:"kaget"`
	Super     string    `json:"super"`
	Jajan     string    `json:"jajan"`
	LastReset time.Time `json:"last_reset"`
}

type RequestContext struct {
	Path           string
	Kategori       string
	Tujuan         string
	IdTrx          string
	IdProduk       string
	ClientCallback string
	RewrittenURL   string
	StartTime      time.Time
}

type PendingRequest struct {
	Ctx *RequestContext
	Ch  chan string
}
