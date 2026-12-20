package gospec

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnknownRouterModes(t *testing.T) {
	for _, tc := range []struct {
		dir, pkg, recv, fn    string
		method, path, handler int
	}{
		{"custom-http", "example.org/custom-http", "app", "attach", 2, 1, 0},
		{"custom-fast", "example.org/custom-fast", "handlerSet", "put", 2, 0, 1},
		{"registry", "example.org/registry", "", "register", 0, 1, 3},
		{"dual", "example.org/dual", "", "collection", 1, 3, 2},
		{"external", "example.org/transport", "", "Mount", 2, 3, 0},
	} {
		t.Run(tc.dir, func(t *testing.T) {
			dir := filepath.Join("integration", tc.dir)
			run := func(b *Builder) []byte {
				t.Helper()
				raw, issues, err := b.Dir(dir).Strict(true).Build(t.Context())
				if err != nil || len(issues) > 0 || bytes.Count(raw, []byte(`"operationId"`)) != 5 {
					t.Fatal(issues, err, string(raw))
				}
				return raw
			}
			want := run(New())
			sym := Selector{tc.pkg, tc.recv, tc.fn}
			override := Adapter{Symbol: sym, Action: Register, MethodArg: Argument(tc.method), Path: tc.path, Handler: tc.handler}
			if !bytes.Equal(want, run(New().Adapters(override))) {
				t.Fatal("external adapter contract drift")
			}
			bad := override
			bad.MethodArg = Argument(tc.path)
			if !bytes.Equal(want, run(New().Adapters(bad).WithoutAdapters(sym))) {
				t.Fatal("disabled adapter changed auto discovery")
			}
			if _, issues, err := New().Dir(dir).Adapters(bad).Strict(true).Build(t.Context()); err == nil || len(issues) == 0 || issues[0].Code != "DYNAMIC_ROUTE" {
				t.Fatal("adapter not exercised", err, issues)
			}
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(dir)); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "main.go")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			source := strings.Replace(string(data), "import (", "import (\n \"os\"", 1)
			source = strings.Replace(source, `"/api/v1/items"`, `os.Getenv("DYNAMIC_PATH")`, 1)
			if err = os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			raw, issues, err := New().Dir(root).Build(t.Context())
			if err != nil || len(issues) != 1 || issues[0].Code != "DYNAMIC_ROUTE" || !strings.Contains(issues[0].Source, ".go:") || bytes.Count(raw, []byte(`"operationId"`)) != 4 {
				t.Fatal(err, issues, bytes.Count(raw, []byte(`"operationId"`)))
			}
		})
	}
}
