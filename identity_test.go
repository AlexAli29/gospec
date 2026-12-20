package gospec

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestE06StableIdentity(t *testing.T) {
	const name = "PriceChange"
	registry := Identity{ID: "price-change.v1", Name: name, Symbols: []Selector{
		{Package: "example.org/api/internal/requests", Name: name},
		{Package: "example.org/moved/dto", Name: name},
	}}
	compile := func(moved, other, conflict bool) *Builder {
		t.Helper()
		b := fixture(t, "").Identities(registry)
		write := func(path, data string) {
			t.Helper()
			path = filepath.Join(b.dir, path)
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		write("go.mod", "module example.org/api\n\ngo 1.26.0\nrequire example.org/moved v0.0.0\nreplace example.org/moved => ./moved\n")
		write("moved/go.mod", "module example.org/moved\n\ngo 1.26.0\n")
		dto := "package dto\ntype " + name + " struct { ID string }"
		write("internal/requests/model.go", dto)
		write("moved/dto/renamed.go", "package dto\ntype Extra struct{A int}\n"+strings.TrimPrefix(dto, "package dto\n"))
		pkg := "example.org/api/internal/requests"
		if moved {
			pkg = "example.org/moved/dto"
		}
		imports := fmt.Sprintf("import(\"net/http\";\"encoding/json\";model %q", pkg)
		body := func(prefix, route string) string {
			return fmt.Sprintf(`http.HandleFunc("GET %s",func(w http.ResponseWriter,r *http.Request){json.NewEncoder(w).Encode(%s.%s{})});`, route, prefix, name)
		}
		register := body("model", "/prices")
		if other {
			write("archive/old.go", "package archive\ntype "+name+" struct{Revision int}")
			imports += `;alt "example.org/api/archive"`
			register += body("alt", "/archive")
		}
		if conflict {
			imports += `;other "example.org/moved/dto"`
			register += body("other", "/current")
		}
		write("api.go", "package api\n"+imports+")\nfunc mount(){"+register+"}")
		return b
	}
	before, _, err := compile(false, false, false).Build(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	after, issues, err := compile(true, false, false).Build(t.Context())
	if err != nil || len(issues) != 0 || !bytes.Equal(before, after) {
		t.Fatal(err, issues, string(before), string(after))
	}
	doc := mustBuild(t, compile(true, true, false))
	schemas := object(object(doc["components"])["schemas"])
	if len(schemas) != 2 || schemas[name] == nil || object(object(schemas[name])["properties"])["ID"] == nil {
		t.Fatal(schemas)
	}
	if _, _, err := compile(false, false, true).Build(t.Context()); err == nil || !strings.Contains(err.Error(), "IDENTITY") {
		t.Fatal(err)
	}
	for _, b := range []*Builder{New().Identities(Identity{}), New().Identities(registry, registry), New().Naming("bad"), New().Identities(registry).Alias("example.org/moved/dto", name, "X")} {
		if _, _, err := b.Build(t.Context()); err == nil {
			t.Fatal("ambiguous configuration")
		}
	}
}
func TestScopedIdentityAndChain(t *testing.T) {
	b := fixture(t, `import ("net/http";"encoding/json")
 type Inner struct { Value bool }
 type Outer struct { Data []Inner }
 func serve(w http.ResponseWriter,r *http.Request){type Result struct{Code int};json.NewEncoder(w).Encode(Result{})}
 func more(w http.ResponseWriter,r *http.Request){type Result struct{Name string};json.NewEncoder(w).Encode(Result{})}
 func mount(){http.HandleFunc("GET /a",serve);http.HandleFunc("GET /b",more);http.HandleFunc("GET /c",func(w http.ResponseWriter,r *http.Request){json.NewEncoder(w).Encode(Outer{})})}`).Naming(QualifiedNames)
	doc := mustBuild(t, b)
	schemas := object(object(doc["components"])["schemas"])
	if len(schemas) != 4 || schemas["Result"] != nil || schemas["Outer"] != nil {
		t.Fatal(schemas)
	}
	var calls int
	b.Rules(Rule{Name: "nested", Field: "Value", Apply: func(_ context.Context, f *Field) error {
		if len(f.Chain) != 2 || f.Chain[0].Obj().Name() != "Outer" || f.Chain[1].Obj().Name() != "Inner" || !f.Original.Required || f.Original.Nullable {
			t.Fatal(f)
		}
		calls++
		f.Required = false
		return nil
	}})
	log, err := b.Explain(t.Context(), "Inner.Value")
	if err != nil || len(log) != 1 || calls != 1 || !strings.Contains(log[0].Decision, "nested(required=false") {
		t.Fatal(err, calls, log)
	}
}
