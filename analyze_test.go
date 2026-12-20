package gospec

import (
	"context"
	"github.com/AlexAli29/gospec/internal/registry"
	"path/filepath"
	"strings"
	"testing"
)

func TestFlow(t *testing.T) {
	for _, tc := range []struct {
		dir  string
		want []string
	}{
		{"testdata/flow", []string{"GET /v2/accounts 200 Envelope[Account]", "GET /v2/labels 202 Envelope[Label]"}},
		{"testdata/http", []string{"POST /items/{id} 400 string 201 Result"}},
	} {
		t.Run(tc.dir, func(t *testing.T) {
			p, err := analyze(context.Background(), New().Dir(tc.dir))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, op := range p.routes {
				s := op.method + " " + op.path
				for _, out := range op.responses {
					typ := ""
					if out.typ != nil {
						typ = strings.ReplaceAll(out.typ.String(), "example.org/flow.", "")
						typ = strings.ReplaceAll(typ, "github.com/AlexAli29/gospec/testdata/http.", "")
					}
					s += " " + out.code + " " + typ
				}
				got = append(got, s)
			}
			if strings.Join(got, ";") != strings.Join(tc.want, ";") {
				t.Fatalf("got %v issues %v", got, p.issues)
			}
		})
	}
}
func TestNativeContracts(t *testing.T) {
	apps, err := filepath.Glob("integration/*/main.go")
	if err != nil || len(apps) != 44 {
		t.Fatal(apps, err)
	}
	for _, file := range apps {
		dir := filepath.Dir(file)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			raw, issues, err := New().Dir(dir).Strict(true).Build(context.Background())
			if err != nil {
				t.Fatal(issues, err)
			}
			doc, err := Decode(raw)
			if err != nil {
				t.Fatal(err)
			}
			paths := object(doc["paths"])
			if len(paths) != 2 {
				t.Fatal(paths)
			}
			count := 0
			for _, p := range paths {
				count += len(object(p))
			}
			if count != 5 {
				t.Fatal(count)
			}
			for _, rule := range registry.Common {
				parts := strings.Fields(rule)
				path, _, _ := strings.Cut(parts[1], "?")
				op := object(object(paths[path])[strings.ToLower(parts[0])])
				responses := object(op["responses"])
				i := 2
				if parts[0] == "POST" || parts[0] == "PATCH" {
					schema := object(object(object(object(op["requestBody"])["content"])[jsonMedia])["schema"])
					if schema["$ref"] != "#/components/schemas/"+parts[i] {
						t.Fatal(rule, schema)
					}
					i++
				}
				for ; i < len(parts); i += 2 {
					response := object(responses[parts[i]])
					if response == nil {
						t.Fatal(rule, responses)
					}
					if parts[i+1] == "empty" {
						if response["content"] != nil {
							t.Fatal(response)
						}
						continue
					}
					schema := object(object(object(response["content"])[jsonMedia])["schema"])
					if schema["$ref"] != "#/components/schemas/"+parts[i+1] {
						t.Fatal(rule, schema)
					}
				}
			}
		})
	}
}
