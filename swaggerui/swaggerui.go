// Package swaggerui serves the official Swagger UI and a GoSpec document
// inside an existing HTTP server. It never opens a listener or runs Go tooling.
package swaggerui

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/AlexAli29/gospec"
)

// Option configures the embedded UI.
type Option struct{ readOnly bool }

// ReadOnly hides Swagger UI's "Try it out" controls. Enforce API permissions
// separately in the application's own middleware.
func ReadOnly() Option { return Option{readOnly: true} }

// Mount adds GET and HEAD routes at /docs/ and /openapi.json to mux.
// The document may be GoSpec JSON or YAML. It is validated and snapshotted
// before registration. Like ServeMux.Handle, conflicting patterns panic.
func Mount(mux *http.ServeMux, spec []byte, options ...Option) error {
	if mux == nil {
		return errors.New("swaggerui: nil mux")
	}
	if err := gospec.Validate(spec); err != nil {
		return fmt.Errorf("swaggerui: %w", err)
	}
	if !json.Valid(spec) {
		doc, err := gospec.Decode(spec)
		if err != nil {
			return err
		}
		spec, err = json.Marshal(doc)
		if err != nil {
			return err
		}
	}

	page := index
	for _, opt := range options {
		if opt.readOnly {
			page = strings.Replace(page, `id="swagger-ui"`, `id="swagger-ui" data-read-only`, 1)
			break
		}
	}
	mux.Handle("GET /openapi.json", content("application/json", string(spec)))
	mux.Handle("GET /docs/{$}", content("text/html; charset=utf-8", page))
	mux.Handle("GET /docs/init.js", content("text/javascript; charset=utf-8", initializer))
	mux.Handle("GET /docs/swagger-ui-bundle.js", content("text/javascript; charset=utf-8", bundle))
	mux.Handle("GET /docs/swagger-ui.css", content("text/css; charset=utf-8", stylesheet))
	mux.Handle("GET /docs/LICENSE", content("text/plain; charset=utf-8", license))
	mux.Handle("GET /docs/NOTICE", content("text/plain; charset=utf-8", notice))
	mux.Handle("GET /docs/swagger-ui-bundle.js.LICENSE.txt", content("text/plain; charset=utf-8", thirdParty))
	return nil
}

// Wrap adds /docs/ and /openapi.json in front of any http.Handler, including
// framework routers. All other requests reach next unchanged. Put shared
// authentication outside the returned handler to protect the documentation.
func Wrap(next http.Handler, spec []byte, options ...Option) (http.Handler, error) {
	if next == nil {
		return nil, errors.New("swaggerui: nil handler")
	}
	mux := http.NewServeMux()
	if err := Mount(mux, spec, options...); err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/openapi.json" || path == "/docs" || strings.HasPrefix(path, "/docs/") {
			mux.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	}), nil
}

func content(media, data string) http.Handler {
	// Only scripts and styles can be cached. Revalidate them across upgrades.
	var etag string
	if strings.HasPrefix(media, "text/javascript") || strings.HasPrefix(media, "text/css") {
		etag = fmt.Sprintf(`"%x"`, sha256.Sum256([]byte(data)))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Type", media)
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if etag != "" {
			h.Set("Cache-Control", "private, no-cache")
			h.Set("ETag", etag)
		} else {
			h.Set("Cache-Control", "no-store")
		}
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader(data))
	})
}

var (
	//go:embed index.html
	index string
	//go:embed init.js
	initializer string
	//go:embed assets/swagger-ui-bundle.js
	bundle string
	//go:embed assets/swagger-ui.css
	stylesheet string
	//go:embed assets/LICENSE
	license string
	//go:embed assets/NOTICE
	notice string
	//go:embed assets/swagger-ui-bundle.js.LICENSE.txt
	thirdParty string
)
