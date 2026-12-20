package main

import (
	"embed"
	"encoding/json"
	"net/http"

	"github.com/AlexAli29/gospec"
	"github.com/AlexAli29/gospec/swaggerui"
)

//go:embed web/*
var assets embed.FS

func documentation(data []byte, format string) (http.Handler, error) {
	doc, err := gospec.Decode(data)
	if err != nil {
		return nil, err
	}
	contract, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	if format == "yml" {
		format = "yaml"
	}
	mux := http.NewServeMux()
	// The CLI has no application backend. Only the in-process integration
	// enables Swagger UI's request controls by default.
	if err := swaggerui.Mount(mux, data, swaggerui.ReadOnly()); err != nil {
		return nil, err
	}
	serveBytes := func(route, kind string, raw []byte) {
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", kind)
			_, _ = w.Write(raw)
		})
	}
	for _, asset := range []struct{ path, file, media string }{
		{"/{$}", "index.html", "text/html; charset=utf-8"},
		{"/view.css", "view.css", "text/css; charset=utf-8"},
		{"/view.js", "view.js", "text/javascript; charset=utf-8"},
	} {
		raw, err := assets.ReadFile("web/" + asset.file)
		if err != nil {
			return nil, err
		}
		serveBytes(asset.path, asset.media, raw)
	}
	serveBytes("/spec", "application/"+format, data)
	serveBytes("/contract.json", "application/json", contract)
	return mux, nil
}
