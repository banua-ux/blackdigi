package main

import "fmt"

func rewritePath(ctx *RequestContext) string {
	switch ctx.Path {
	case "/hot":
		return fmt.Sprintf("http://localhost:9000/Hot Promo.%s.LINKAJA.FULL.R*%s", ctx.Tujuan, ctx.IdTrx)
	case "/kaget":
		return fmt.Sprintf("http://localhost:9000/Kaget.%s.LINKAJA.R*%s", ctx.Tujuan, ctx.IdTrx)
	case "/super":
		return fmt.Sprintf("http://localhost:9000/Super Kaget.%s.LINKAJA.R*%s", ctx.Tujuan, ctx.IdTrx)
	case "/jajan":
		return fmt.Sprintf("http://localhost:9000/Jajan.%s.LINKAJA.R*%s", ctx.Tujuan, ctx.IdTrx)
	case "/check":
		if ctx.Kategori == "simpati" {
			return fmt.Sprintf("http://localhost:9000/CEK.%s.LINKAJA.R*%s", ctx.Tujuan, ctx.IdTrx)
		}
		if ctx.Kategori == "byu" {
			return fmt.Sprintf("http://localhost:9000/CEK.BYUPID-%s.LINKAJA.R*%s", ctx.Tujuan, ctx.IdTrx)
		}
	case "/transaksi", "/tarnsaksi":
		if ctx.Kategori == "simpati" {
			return fmt.Sprintf("http://localhost:9000/BYR.%s.LINKAJA.R*%s", ctx.Tujuan, ctx.IdTrx)
		}
		if ctx.Kategori == "byu" {
			return fmt.Sprintf("http://localhost:9000/BYUPID-%s.LINKAJA.R*%s", ctx.Tujuan, ctx.IdTrx)
		}
	}

	return ""
}
