package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLocalDocumentation(t *testing.T) {
	raw := []byte("openapi: 3.1.2\ninfo:\n  title: '<img src=x onerror=alert(1)>'\n  version: '1'\npaths: {}\n")
	handler, err := documentation(raw, "yml")
	if err != nil {
		t.Fatal(err)
	}
	for path, kind := range map[string]string{
		"/": "text/html", "/view.css": "text/css", "/view.js": "text/javascript",
		"/contract.json": "application/json", "/spec": "application/yaml",
		"/docs/": "text/html", "/openapi.json": "application/json",
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), kind) || w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "script-src 'self'") {
			t.Fatal(path, w.Header(), w.Code)
		}
		if path != "/spec" && strings.Contains(w.Body.String(), "<img") {
			t.Fatal("untrusted document markup interpolated into", path)
		}
		if path == "/spec" && w.Body.String() != string(raw) {
			t.Fatal("raw specification changed")
		}
		if path == "/docs/" && !strings.Contains(w.Body.String(), "data-read-only") {
			t.Fatal("CLI enabled interactive requests without an API backend")
		}
		if (path == "/contract.json" || path == "/openapi.json") && !json.Valid(w.Body.Bytes()) {
			t.Fatal(w.Body.String())
		}
	}
	for _, path := range []string{"/view.html", "/go.mod", "/spec/other"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != 404 {
			t.Fatal(path, w.Code)
		}
	}
	if _, err := documentation([]byte("malformed"), "json"); err == nil {
		t.Fatal("accepted invalid source")
	}
}
