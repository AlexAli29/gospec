package codecs

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AlexAli29/gospec"
)

func TestCodecs(t *testing.T) {
	raw, issues, err := gospec.New().Packages(".").Build(context.Background())
	if err != nil {
		t.Fatal(err, issues)
	}
	if len(issues) != 0 {
		t.Error(issues)
	}
	var doc struct {
		Paths map[string]map[string]struct {
			RequestBody struct{ Content map[string]json.RawMessage }
			Responses   map[string]struct{ Content map[string]json.RawMessage }
		}
	}
	if err = json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	type sample struct{ media, data, empty, zero, bad string }
	samples := map[string]sample{
		"xml":       {"application/xml", "<Input><id>x</id></Input>", "<Input/>", "<Input><id></id></Input>", "<Input>"},
		"yaml":      {"application/yaml", "id: x\n", "{}", "id: \"\"\n", "["},
		"msgpack":   {"application/msgpack", "\x81\xa2id\xa1x", "\x80", "\x81\xa2id\xa0", "\xc1"},
		"proto":     {"application/protobuf", "\x0a\x01x", "", "", "\x0a"},
		"protojson": {"application/json", `"x"`, `""`, `""`, "{"},
	}
	for _, name := range []string{"json", "jsoniter", "sonic", "easyjson", "fastjson", "jsonv2"} {
		if name == "jsonv2" && !v2Available {
			continue
		}
		samples[name] = sample{"application/json", `{"id":"x"}`, "{}", `{"id":""}`, "{"}
	}
	if dir := os.Getenv("GOSPEC_CODEC_EXPORT"); dir != "" {
		for _, version := range []string{"3.0.4", "3.1.2", "3.2.1"} {
			data, issues, err := gospec.New().Packages(".").Strict(true).Dialect(version).Build(t.Context())
			if err != nil || len(issues) > 0 {
				t.Fatal(err, issues)
			}
			if err = os.WriteFile(filepath.Join(dir, version+".json"), data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		if _, _, err := gospec.New().Packages(".").Strict(true).Dialect("2").Build(t.Context()); err == nil || !strings.Contains(err.Error(), "mixed media") {
			t.Fatal("expected Swagger 2 mixed-media rejection", err)
		}
	}
	for _, mode := range []string{"plain", "cors", "gzip", "basic", "recovery"} {
		t.Run(mode, func(t *testing.T) {
			server := httptest.NewServer(instrument(mode, Server()))
			defer server.Close()
			if mode == "basic" || mode == "recovery" {
				res, err := http.Get(server.URL + "/probe")
				if err != nil {
					t.Fatal(err)
				}
				res.Body.Close()
				if mode == "basic" && res.StatusCode != 401 || mode == "recovery" && res.StatusCode != 500 {
					t.Fatal(res.Status)
				}
			}
			for name, s := range samples {
				t.Run(name, func(t *testing.T) {
					op := doc.Paths["/"+name]["post"]
					if op.RequestBody.Content[s.media] == nil || op.Responses["201"].Content[s.media] == nil {
						t.Errorf("missing contract for %s", s.media)
					}
					for i, v := range []string{s.data, s.empty, s.bad} {
						req, err := http.NewRequestWithContext(t.Context(), "POST", server.URL+"/"+name, strings.NewReader(v))
						if err != nil {
							t.Fatal(err)
						}
						req.Header.Set("Content-Type", s.media)
						if mode == "basic" {
							req.SetBasicAuth("wire", "test")
						}
						if mode == "cors" {
							req.Header.Set("Origin", "https://example.org")
						}
						res, err := http.DefaultClient.Do(req)
						if err != nil {
							t.Fatal(err)
						}
						b, err := io.ReadAll(res.Body)
						res.Body.Close()
						if err != nil {
							t.Fatal(err)
						}
						if mode == "gzip" && !res.Uncompressed {
							t.Error("expected compressed response")
						}
						if mode == "cors" && res.Header.Get("Access-Control-Allow-Origin") != "https://example.org" {
							t.Error(res.Header)
						}
						want := []string{s.data, s.zero, "decode\n"}[i]
						status := []int{201, 201, 400}[i]
						if res.StatusCode != status || string(b) != want || i < 2 && res.Header.Get("Content-Type") != s.media {
							t.Errorf("%d got %d %q want %d %q", i, res.StatusCode, b, status, want)
						}
					}
				})
			}

		})
	}
}

type gzipWriter struct {
	http.ResponseWriter
	g *gzip.Writer
}

func (w gzipWriter) Write(b []byte) (int, error) { return w.g.Write(b) }

func instrument(mode string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch mode {
		case "gzip":
			w.Header().Set("Content-Encoding", "gzip")
			z := gzip.NewWriter(w)
			defer z.Close()
			w = gzipWriter{w, z}
		case "cors":
			if r.Header.Get("Origin") == "https://example.org" {
				w.Header().Set("Access-Control-Allow-Origin", "https://example.org")
			}
		case "basic":
			user, pass, ok := r.BasicAuth()
			if !ok || user != "wire" || pass != "test" {
				http.Error(w, "denied", http.StatusUnauthorized)
				return
			}
		case "recovery":
			defer func() {
				if v := recover(); v != nil {
					http.Error(w, "recovered", 500)
				}
			}()
			if r.URL.Path == "/probe" {
				panic("probe")
			}
		}
		next.ServeHTTP(w, r)
	})
}
