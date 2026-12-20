package swaggerui_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AlexAli29/gospec/swaggerui"
)

const sample = `{"openapi":"3.1.2","info":{"title":"Catalog","version":"1"},"paths":{}}`

func request(h http.Handler, method, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

func TestMount(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(r.PathValue("id")))
	})
	data := []byte(sample)
	if err := swaggerui.Mount(mux, data); err != nil {
		t.Fatal(err)
	}
	clear(data)
	if w := request(mux, "GET", "/products/42"); w.Code != 200 || w.Body.String() != "42" {
		t.Fatal(w)
	}
	if w := request(mux, "GET", "/docs"); w.Code/100 != 3 || w.Header().Get("Location") != "/docs/" {
		t.Fatal(w)
	}
	for path, media := range map[string]string{
		"/docs/": "text/html", "/openapi.json": "application/json",
		"/docs/swagger-ui.css": "text/css", "/docs/swagger-ui-bundle.js": "text/javascript",
		"/docs/init.js": "text/javascript", "/docs/LICENSE": "text/plain",
		"/docs/NOTICE": "text/plain", "/docs/swagger-ui-bundle.js.LICENSE.txt": "text/plain",
	} {
		t.Run(path, func(t *testing.T) {
			w := request(mux, "GET", path)
			if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), media) || w.Body.Len() == 0 {
				t.Fatal(w.Code, w.Header())
			}
			if w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "connect-src 'self'") {
				t.Fatal(w.Header())
			}
			if path == "/openapi.json" && (w.Body.String() != sample || w.Header().Get("Cache-Control") != "no-store") {
				t.Fatal("spec snapshot changed")
			}
			if media == "text/javascript" || media == "text/css" {
				if w.Header().Get("ETag") == "" || w.Header().Get("Cache-Control") != "private, no-cache" {
					t.Fatal(w.Header())
				}
				req := httptest.NewRequest(http.MethodGet, path, nil)
				req.Header.Set("If-None-Match", w.Header().Get("ETag"))
				hit := httptest.NewRecorder()
				mux.ServeHTTP(hit, req)
				if hit.Code != http.StatusNotModified || hit.Body.Len() != 0 {
					t.Fatal("expected revalidation without downloading the asset", hit.Code)
				}
			}
			head := request(mux, "HEAD", path)
			if head.Code != 200 || head.Body.Len() != 0 || head.Header().Get("Content-Length") != w.Header().Get("Content-Length") {
				t.Fatal(head.Code, head.Header())
			}
			if bad := request(mux, "POST", path); bad.Code != 405 {
				t.Fatal(bad.Code)
			}
		})
	}
	for _, path := range []string{"/", "/docs/go.mod", "/docs/assets/", "/docs/secret.js", "/openapi.json/other"} {
		if w := request(mux, "GET", path); w.Code != 404 {
			t.Fatal(path, w.Code)
		}
	}
}

func TestInvalidInput(t *testing.T) {
	mux := http.NewServeMux()
	for _, data := range []string{"", "[", "null", "{}", "openapi: broken", sample + "{}", strings.Replace(sample, `"Catalog"`, `"a","title":"b"`, 1)} {
		if err := swaggerui.Mount(mux, []byte(data)); err == nil {
			t.Fatalf("accepted %q", data)
		}
	}
	for _, path := range []string{"/docs/", "/openapi.json"} {
		if w := request(mux, "GET", path); w.Code != 404 {
			t.Fatal("invalid spec registered", path)
		}
	}
	if err := swaggerui.Mount(nil, []byte(sample)); err == nil {
		t.Fatal("accepted nil mux")
	}
	if _, err := swaggerui.Wrap(nil, []byte(sample)); err == nil {
		t.Fatal("accepted nil handler")
	}
}

func TestWrapAndYAML(t *testing.T) {
	fallback := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(202)
		_, _ = w.Write([]byte(r.Method + " " + r.RequestURI))
	})
	raw := []byte("openapi: 3.0.4\ninfo:\n  title: '<script>alert(1)</script>'\n  version: '1'\npaths: {}\nx-counter: 18446744073709551615\n")
	handler, err := swaggerui.Wrap(fallback, raw, swaggerui.ReadOnly())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/", "/docs2", "/openapi.jsonl", "/a//b?x=1", "/api/42"} {
		w := request(handler, "POST", p)
		if w.Code != 202 || w.Body.String() != "POST "+p {
			t.Fatal(p, w.Code, w.Body.String())
		}
	}
	w := request(handler, "GET", "/openapi.json")
	if w.Code != 200 || !json.Valid(w.Body.Bytes()) || !strings.Contains(w.Body.String(), "18446744073709551615") {
		t.Fatal(w.Body.String())
	}
	for _, p := range []string{"/docs/", "/docs/init.js"} {
		body := request(handler, "GET", p).Body.String()
		if strings.Contains(body, "alert(1)") {
			t.Fatal("untrusted markup interpolated", p)
		}
	}
	if w := request(handler, "GET", "/docs/unlisted"); w.Code != 404 {
		t.Fatal(w.Code)
	}
}
