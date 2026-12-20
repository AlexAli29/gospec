package gospec

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDialects(t *testing.T) {
	for _, v := range []string{"3.1.2", "3.0.4", "3.2.1", "2.0"} {
		t.Run(v, func(t *testing.T) {
			var prev Object
			for _, format := range []string{"json", "yaml"} {
				raw, issues, err := New().Dir("testdata/flow").Strict(true).Dialect(v).Format(format).Build(context.Background())
				if err != nil {
					t.Fatal(issues, err)
				}
				obj, err := Decode(raw)
				if err != nil {
					t.Fatal(err)
				}
				if obj["swagger"] != v && obj["openapi"] != v {
					t.Fatal(obj)
				}
				if prev != nil && !reflect.DeepEqual(prev, obj) {
					t.Fatal("format drift", string(raw))
				}
				prev = obj
			}
		})
	}
	if _, _, err := New().Dir("testdata/http").Dialect("2.0").Build(context.Background()); err == nil || !strings.Contains(err.Error(), "mixed media") {
		t.Fatal(err)
	}
	for _, v := range []string{"2.0", "3.9"} {
		if _, _, err := New().Dir("testdata/groups").Dialect(v).Build(context.Background()); err == nil {
			t.Fatal(v)
		}
	}
}
func TestRejectCorruption(t *testing.T) {
	raw, _, err := New().Dir("testdata/http").Build(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for from, to := range map[string]string{
		`"openapi":`:                  `"openapi":"3.1.2","openapi":`,
		`"Code"`:                      `"Code","Code"`,
		`"201":`:                      `"900":`,
		"#/components/schemas/Input":  "#/missing",
		"#/components/schemas/Result": "https://example.org/",
		`"required": true`:            `"required": false`,
	} {
		s := string(raw)
		if from == `"Code"` {
			from = "\n          \"code\"\n"
			to = "\n          \"code\", \"code\"\n"
		}
		bad := strings.Replace(s, from, to, 1)
		if s == bad || Validate([]byte(bad)) == nil {
			t.Errorf("missed %s", from)
		}
	}
}
func TestPlugins(t *testing.T) {
	ctx := context.Background()
	b := New().Dir("testdata/http")
	b.Plugins(Plugin{Name: "invalid", Apply: func(c context.Context, d Object) error {
		if _, _, err := b.Build(c); err == nil {
			t.Fatal("recursive Build succeeded")
		}
		d["paths"] = nil
		return nil
	}})
	if _, _, err := b.Build(ctx); err == nil {
		t.Fatal("accepted invalid plugin output")
	}
	b = New().Dir("testdata/http").Plugins(Plugin{"demo", func(context.Context, Object) error { return errors.New("stop") }})
	if _, _, err := b.Build(ctx); err == nil || !strings.Contains(err.Error(), "demo") {
		t.Fatal(err)
	}
}
func TestCancellation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := New().Output(path).Generate(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := WriteAtomic(ctx, path, []byte("new")); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}
func FuzzDocument(f *testing.F) {
	f.Add([]byte(`{"openapi":"3.1.2","paths":{},"info":{"title":"a","version":"1"}}`))
	f.Add([]byte("a: [b, c]"))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 8192 {
			return
		}
		if Validate(raw) == nil {
			doc, err := Decode(raw)
			if err != nil {
				t.Fatal(err)
			}
			enc, err := json.Marshal(doc)
			if err != nil || Validate(enc) != nil {
				t.Fatal(err)
			}
		}
	})
}
func FuzzNames(f *testing.F) {
	f.Add("9/abc~")
	f.Add("日本語")
	f.Fuzz(func(t *testing.T, s string) {
		n := sanitize(s)
		if n == "" || sanitize(n) != n {
			t.Fatal(n)
		}
	})
}
func TestCache(t *testing.T) {
	cache := new(Cache)
	ctx := context.Background()
	b := New().Dir("testdata/http").Cache(cache)
	a, _, err := b.Build(ctx)
	if err != nil {
		t.Fatal(err)
	}
	a[0] = '!'
	data, _, err := b.Build(ctx)
	if err != nil || cache.Hits() != 1 || data[0] != '{' {
		t.Fatal(cache.Hits(), err)
	}
	_, _, err = b.Title("other").Build(ctx)
	if err != nil || cache.Hits() != 1 {
		t.Fatal(cache.Hits(), err)
	}
}

func TestE17Diff(t *testing.T) {
	raw, _, err := New().Dir("testdata/http").Build(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if delta, err := Diff(raw, raw); err != nil || len(delta) != 0 {
		t.Fatal(delta, err)
	}
	if _, err = Diff(nil, raw); err == nil {
		t.Fatal("empty baseline")
	}
	doc, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	paths := object(doc["paths"])
	op := object(object(paths["/items/{id}"])["post"])
	op["operationId"] = "saveItem"
	op["security"] = []any{}
	object(op["responses"])["500"] = Object{"description": "failed"}
	schemas := object(object(doc["components"])["schemas"])
	object(schemas["Result"])["required"] = []any{}
	revised, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	delta, err := Diff(raw, revised)
	if err != nil || len(delta) != 4 {
		t.Fatal(delta, err)
	}
	delete(paths, "/items/{id}")
	delete(schemas, "Input")
	revised, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	delta, err = Diff(raw, revised)
	if err != nil || len(delta) != 3 {
		t.Fatal(delta, err)
	}
}
func TestPointer(t *testing.T) {
	root := Object{"a/b": Object{"~key": []any{"first"}}}
	for _, path := range []string{"#", "#/a~1b/~0key/0"} {
		if _, ok := pointer(root, path); !ok {
			t.Fatal(path)
		}
	}
	for _, path := range []string{"", "file:///api.json", "#/a~1b/~0key/a", "#/a~1b/~0key/1", "#/a~1b/~0key/0/x", "#/foo"} {
		if _, ok := pointer(root, path); ok {
			t.Fatal(path)
		}
	}
}
func TestInvalidDocuments(t *testing.T) {
	for _, input := range []string{"", "a: [", "---\na: b\n---\nc: d", "a: 2\na: 1", "a: &x b\nc: *x", "{", "{bad", "{} []", `{"x":`, `{"list":[}`, `{"list":[1`, `{"x":` + strings.Repeat("[", 257)} {
		if _, err := Decode([]byte(input)); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	base := `{"openapi":"3.1.2","info":{"title":"Example","version":"2"},"paths":{"/{id}":{"get":{"operationId":"get","parameters":[{"name":"id","in":"path","required":true,"schema":{"type":"string"}}],"responses":{"200":{"description":"ok"}}}}}}`
	if err := Validate([]byte(base)); err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{
		{`"/{id}"`, `"/{name}":{},"/{id}"`},
		{`"/{id}"`, `"invalid"`},
		{`"get":{"operationId"`, `"put":{"operationId":"get","parameters":[{"name":"id","in":"path","required":true}],"responses":{"200":{"description":"ok"}}},"get":{"operationId"`},
		{`"parameters":`, `"ignored":`},
		{`"parameters":[`, `"parameters":[{"name":"Token","in":"header"},{"name":"token","in":"header"},`},
		{`"responses":`, `"requestBody":{"content":{"bad type":{}}},"responses":`},
		{`"responses":`, `"other":`},
		{`"description":"ok"`, `"content":{"bad type":{}},"description":"ok"`},
		{`"description":"ok"`, `"headers":{}`},
		{`"3.1.2"`, `"1.0"`},
	} {
		bad := strings.Replace(base, change[0], change[1], 1)
		if Validate([]byte(bad)) == nil {
			t.Fatal("missed", change)
		}
	}
}

func TestStableConversionError(t *testing.T) {
	optional := func(kind string) Object {
		return Object{"anyOf": []any{Object{"type": kind}, Object{"type": "null"}}}
	}
	for range 32 {
		// Both models require nullable fields that Swagger 2 cannot express.
		schemas := Object{
			"Patch": Object{"properties": Object{"name": optional("string")}},
			"Page": Object{"properties": Object{
				"items": optional("array"),
				"total": Object{"const": nil},
			}},
		}
		doc := Object{"components": Object{"schemas": schemas}}
		err := convert(doc, "2.0")
		if err == nil || err.Error() != "Page: nullable reference or union has no enabled exact conversion to 2.0" {
			t.Fatalf("unexpected first schema error: %v", err)
		}

		paths := Object{
			"/z": Object{"get": Object{"servers": []any{}}},
			"/a": Object{"post": Object{"servers": []any{}}, "get": Object{"parameters": []any{Object{"in": "cookie"}}}},
		}
		err = convert(Object{"paths": paths}, "2.0")
		if err == nil || err.Error() != "cookie not representable in Swagger 2" {
			t.Fatalf("unexpected first operation error: %v", err)
		}

		responses := Object{
			"404": Object{"content": Object{"a": Object{}, "b": Object{}}},
			"200": Object{"content": Object{"application/json": Object{"schema": Object{"type": "null"}}}},
		}
		paths = Object{"/": Object{"get": Object{"responses": responses}}}
		err = convert(Object{"paths": paths}, "2.0")
		if err == nil || err.Error() != "unsupported type union in 2.0" {
			t.Fatalf("unexpected first response error: %v", err)
		}
	}
}

func TestLower(t *testing.T) {
	doc := func(schema Object) Object { return Object{"components": Object{"schemas": Object{"Model": schema}}} }
	for _, c := range []struct {
		schema Object
		key    string
		value  any
	}{
		{Object{"const": true}, "enum", []any{true}},
		{Object{"contentEncoding": "base64"}, "format", "byte"},
		{Object{"exclusiveMinimum": 42}, "minimum", 42},
		{Object{"anyOf": []any{Object{"type": "string"}, Object{"type": "null"}}}, "nullable", true},
		{Object{"$ref": "#/components/schemas/X", "description": "field"}, "allOf", []any{Object{"$ref": "#/components/schemas/X"}}},
	} {
		if err := convert(doc(c.schema), "3.0"); err != nil || !reflect.DeepEqual(c.schema[c.key], c.value) {
			t.Fatal(err, c)
		}
	}
	for _, schema := range []Object{
		{"minimum": 0, "exclusiveMinimum": 1}, {"type": []any{"null", "number"}},
		{"oneOf": []any{true, false}}, {"items": Object{"type": "null"}}, {"properties": Object{"q": Object{"type": "null"}}}, {"allOf": []any{Object{"type": "null"}}},
	} {
		if convert(doc(schema), "2.0") == nil {
			t.Error(schema)
		}
	}
	for _, op := range []Object{
		{"parameters": []any{Object{"in": "cookie"}}},
		{"parameters": []any{Object{"in": "query", "schema": Object{"type": "null"}}}},
		{"requestBody": Object{"content": Object{"a": Object{}, "b": Object{}}}},
		{"requestBody": Object{"content": Object{"a": Object{"schema": Object{"type": "null"}}}}},
	} {
		d := doc(Object{})
		d["paths"] = Object{"/": Object{"get": op}}
		if convert(d, "2.0") == nil {
			t.Error(op)
		}
	}
}

func TestE17DirectionalDiff(t *testing.T) {
	baseline := []byte(`{"openapi":"3.1.2","info":{"title":"x","version":"1"},"paths":{"/thing":{"post":{"requestBody":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/S"}}}},"responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"$ref":"#/components/schemas/S"}}}}}}}},"components":{"schemas":{"S":{"type":"object","required":["state"],"properties":{"state":{"type":"string","enum":["a","b"]},"child":{"$ref":"#/components/schemas/S"}}}}}}`)
	doc, err := Decode(baseline)
	if err != nil {
		t.Fatal(err)
	}
	s := object(object(object(doc["components"])["schemas"])["S"])
	delete(s, "required")
	props := object(s["properties"])
	props["optional"] = Object{"type": "integer"}
	props["state"] = Object{"type": "string", "enum": []string{"a"}}
	props["child"] = Object{"anyOf": []any{props["child"], Object{"type": "null"}}}
	revised, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	changes, err := Diff(baseline, revised)
	if err != nil || len(changes) != 2 {
		t.Fatal(err, changes)
	}
	for _, v := range changes {
		if !strings.Contains(v.Detail, "optional property added") || !strings.Contains(v.Detail, "nullable false to true") {
			t.Fatal(v)
		}
		if v.Kind == "request" && !strings.Contains(v.Detail, "enum changed (breaking)") {
			t.Fatal(v)
		}
		if v.Kind == "response" && !strings.Contains(v.Detail, "no longer required (breaking)") {
			t.Fatal(v)
		}
	}
}
