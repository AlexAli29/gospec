package gospec

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSwaggerUIWorkspace(t *testing.T) {
	repo, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	dir := filepath.Join(root, "service")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", filepath.Join(root, "go.work"))
	for path, data := range map[string]string{
		"go.work":        fmt.Sprintf("go 1.26.0\nuse (\n ./service\n %q\n)\n", filepath.ToSlash(repo)),
		"service/go.mod": "module example.org/service\n\ngo 1.26.0\n",
		"service/main.go": `package main
import (
    "net/http"
    "github.com/AlexAli29/gospec/swaggerui"
)
func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /ready",func(w http.ResponseWriter,r *http.Request){ w.WriteHeader(204) })
    if err := swaggerui.Mount(mux,nil); err != nil { panic(err) }
}`,
	} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	raw, _, err := New().Dir(dir).Strict(true).Build(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	doc, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	paths := object(doc["paths"])
	if len(paths) != 1 || paths["/ready"] == nil {
		t.Fatalf("unexpected application paths %v", paths)
	}
}

func TestWorkspaceAndCache(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GOWORK", filepath.Join(root, "go.work"))
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.work", "go 1.26.0\nuse (\n ./app\n ./routes\n)\n")
	for _, module := range []string{"app", "routes"} {
		write(module+"/go.mod", "module example.org/"+module+"\ngo 1.26.0\n")
	}
	write("app/main.go", `package main
 import("example.org/routes";"net/http")
 func main(){routes.Register(http.NewServeMux())}`)
	write("routes/routes.go", `package routes
 import("net/http";"encoding/json")
 func Register(m *http.ServeMux){
  m.HandleFunc("GET /info",func(w http.ResponseWriter,r *http.Request){json.NewEncoder(w).Encode(Info{})})
 }`)
	write("routes/info.go", "package routes\ntype Info struct{Version string}")
	write("routes/feature.go", "//go:build feature\n\npackage routes\nimport \"net/http\"\nfunc init(){http.HandleFunc(\"GET /tagged\",func(w http.ResponseWriter,r *http.Request){w.WriteHeader(204)})}")
	cache := new(Cache)
	app := filepath.Join(root, "app")
	b := New().Dir(app).Strict(true).Cache(cache)
	build := func(b *Builder) []byte {
		t.Helper()
		raw, issues, err := b.Build(t.Context())
		if err != nil || len(issues) > 0 {
			t.Fatal(err, issues)
		}
		return raw
	}
	one := build(b)
	if !bytes.Equal(one, build(New().Dir(root))) || !bytes.Equal(one, build(b)) || cache.Hits() != 1 {
		t.Fatal("workspace and member analysis differ", cache.Hits())
	}
	t.Run("symlink", func(t *testing.T) {
		alias := filepath.Join(t.TempDir(), "workspace")
		if err := os.Symlink(root, alias); err != nil {
			if runtime.GOOS == "windows" {
				t.Skipf("cannot create directory symlink: %v", err)
			}
			t.Fatal(err)
		}
		t.Setenv("GOWORK", filepath.Join(alias, "go.work"))
		cache := new(Cache)
		member := New().Dir(filepath.Join(alias, "app")).Strict(true).Cache(cache)
		for range 2 {
			if got := mustBuild(t, member); object(got["paths"])["/info"] == nil {
				t.Fatal("missing workspace route")
			}
		}
		if cache.Hits() != 1 {
			t.Fatalf("expected a cache hit through a symlink, got %d", cache.Hits())
		}
	})
	cache.data[0] = '?'
	if !bytes.Equal(one, build(b)) || cache.Hits() != 1 {
		t.Fatal("cache accepted corruption")
	}
	write("routes/info.go", "package routes\ntype Info struct{Version int}")
	two := build(b)
	if bytes.Equal(one, two) || !bytes.Equal(two, build(New().Dir(app))) {
		t.Fatal("edited dependency")
	}
	tagged := build(b.BuildTags("feature"))
	if !bytes.Contains(tagged, []byte("/tagged")) || !bytes.Equal(tagged, build(New().Dir(app).BuildTags("feature"))) {
		t.Fatal("tag missed")
	}
	if err := os.Rename(filepath.Join(root, "routes/feature.go"), filepath.Join(root, "routes/old.txt")); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(two, build(b)) {
		t.Fatal("removed route survives in cache")
	}
	plugin := Plugin{"version", func(_ context.Context, d Object) error { d["x-test"] = true; return nil }}
	if !bytes.Contains(build(b.Plugins(plugin)), []byte("x-test")) {
		t.Fatal("plugin bypassed")
	}
}

func TestAnalysisTestFiles(t *testing.T) {
	b := fixture(t, `import "net/http"
 func routes(){http.HandleFunc("GET /real",func(w http.ResponseWriter,r *http.Request){ w.WriteHeader(204) })}`)
	path := filepath.Join(b.dir, "more_test.go")
	if err := os.WriteFile(path, []byte(`package api
 import("net/http";"testing")
 func TestOnly(t *testing.T){http.HandleFunc("GET /test",func(w http.ResponseWriter,r *http.Request){w.WriteHeader(204)});panic("test must never run")}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, enabled := range []bool{false, true} {
		got := mustBuild(t, b.Tests(enabled))
		paths := object(got["paths"])
		if paths["/real"] == nil || (paths["/test"] != nil) != enabled {
			t.Fatal(enabled, paths)
		}
	}
}

func TestDiagnosticContext(t *testing.T) {
	b := fixture(t, `import "net/http"
 func endpoint(w http.ResponseWriter,r *http.Request){http.Error(w,"denied",403)}
 func mount(){http.HandleFunc("GET /private",endpoint)}`)
	_, issues, err := b.Build(t.Context())
	if err != nil || len(issues) != 1 {
		t.Fatal(issues, err)
	}
	d := issues[0]
	if d.Severity != "warning" || d.Operation != "GET /private" || d.Code != "SECURITY" || d.Recommendation == "" || d.Source == "" {
		t.Fatal(d)
	}
}

func TestSourceBudget(t *testing.T) {
	b := New().Dir("testdata/http").Limits(Limits{SourceBytes: 1})
	for _, strict := range []bool{false, true} {
		raw, issues, err := b.Strict(strict).Build(t.Context())
		if strict != (err != nil) || len(issues) == 0 || issues[0].Code != "LIMIT" || issues[0].Source != "http" || bytes.Contains(raw, []byte("/items")) {
			t.Fatal(err, issues, string(raw))
		}
	}
	if _, issues, err := b.Limits(Limits{SourceBytes: 1 << 20}).Build(t.Context()); err != nil || len(issues) != 0 {
		t.Fatal(issues, err)
	}
}
