package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPeerRateLimit(t *testing.T) {
	h := router()
	for i := 0; i <= 100; i++ {
		r := httptest.NewRequest("GET", "/api/v1/items", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		want := http.StatusOK
		if i == 100 {
			want = http.StatusTooManyRequests
		}
		if w.Code != want {
			t.Fatal(i, w.Code)
		}
	}
}
