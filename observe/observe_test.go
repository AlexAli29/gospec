package observe

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMetadata(t *testing.T) {
	for _, flush := range []bool{false, true} {
		var i Inventory
		rr := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/users/private?token=hidden", nil)
		i.Handler("/users/{id}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := w.(http.Hijacker); ok {
				t.Fatal("unexpected hijacker")
			}
			w.Header().Set("Trailer", "Checksum")
			if flush {
				w.(http.Flusher).Flush()
			}
			w.WriteHeader(201)
			w.WriteHeader(500)
			w.Header().Set("Checksum", "ok")
		})).ServeHTTP(rr, req)
		if rr.Flushed != flush || i.Events()[0] != (Event{"GET", "/users/{id}", rr.Code}) || rr.Result().Trailer.Get("Checksum") != "ok" {
			t.Fatal(i.Events(), rr)
		}
		d := i.Compare([]string{"GET /users/{id}", "POST /users"}, []string{"GET /users/{id}", "GET /bad"})
		if len(d.Missed) != 1 || len(d.Uncalled) != 1 || len(d.Extra) != 1 {
			t.Fatal(d)
		}
	}
}
