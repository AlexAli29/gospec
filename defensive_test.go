package gospec

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestDynamicStatus(t *testing.T) {
	b := fixture(t, `import("encoding/json";"net/http";"strconv")
 type Problem struct{ Message string }
 func register(m *http.ServeMux){
  m.HandleFunc("GET /dynamic",func(w http.ResponseWriter,r *http.Request){
   status,_:=strconv.Atoi(r.URL.Query().Get("status"))
   w.WriteHeader(status)
   json.NewEncoder(w).Encode(Problem{})
  })
  m.HandleFunc("GET /early",func(w http.ResponseWriter,r *http.Request){
   w.WriteHeader(103)
   w.WriteHeader(201)
   json.NewEncoder(w).Encode(Problem{})
  })
 }`)
	data, issues, err := b.Build(t.Context())
	if err != nil || len(issues) != 1 || issues[0].Code != "STATUS" {
		t.Fatal(err, issues)
	}
	doc, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	for path, code := range map[string]string{"/dynamic": "default", "/early": "201"} {
		op := object(object(object(doc["paths"])[path])["get"])
		responses := object(op["responses"])
		if len(responses) != 1 || responses[code] == nil {
			t.Fatal(path, responses)
		}
	}
	if _, _, err = b.Strict(true).Build(t.Context()); err == nil {
		t.Fatal("accepted dynamic status")
	}
}
func TestCallbackFailures(t *testing.T) {
	for _, name := range []string{"field", "operation", "document", "empty"} {
		t.Run(name, func(t *testing.T) {
			b := New().Dir("testdata/http")
			switch name {
			case "field":
				b.Rules(Rule{Name: name, Apply: func(context.Context, *Field) error { panic("private details") }})
			case "operation":
				b.Operations(OperationRule{name, func(context.Context, *Operation) error { panic("private details") }})
			case "document":
				b.Plugins(Plugin{name, func(context.Context, Object) error { panic("private details") }})
			case "empty":
				b.Rules(Rule{Name: name, Apply: func(_ context.Context, f *Field) error { f.Description = "test"; f.Schema = nil; return nil }})
			}
			if _, _, err := b.Build(t.Context()); err == nil || !strings.Contains(err.Error(), name) || strings.Contains(err.Error(), "private details") {
				t.Fatal(err)
			}
		})
	}
}

func TestNestedDialectConstraints(t *testing.T) {
	doc := func(s any) Object { return Object{"components": Object{"schemas": Object{"Model": s}}} }
	for _, test := range []struct {
		base Object
		key  string
		val  any
	}{
		{Object{"type": "string", "contentEncoding": "base64"}, "format", "byte"},
		{Object{"type": "integer", "exclusiveMinimum": 5}, "minimum", 5},
	} {
		s := Object{"anyOf": []any{test.base, Object{"type": "null"}}}
		if err := convert(doc(s), "3.0"); err != nil || s["nullable"] != true || s[test.key] != test.val || s["contentEncoding"] != nil {
			t.Errorf("lost inner constraint: %v %v", s, err)
		}
	}
	for _, s := range []any{
		false, Object{"properties": Object{"x": true}}, Object{"items": false},
		Object{"examples": []any{"x", "y"}}, Object{"contentEncoding": "custom"},
		Object{"oneOf": []any{false, true}}, Object{"const": "a", "enum": []any{"b"}},
		Object{"anyOf": []any{Object{"type": "string", "const": "x"}, Object{"type": "null"}}},
		Object{"anyOf": []any{Object{"type": "number"}, Object{"type": "null"}}, "type": "number"},
		Object{"type": "string", "patternProperties": Object{}},
	} {
		if err := convert(doc(s), "3.0"); err == nil {
			t.Errorf("silent conversion of %v", s)
		}
	}
	s := Object{"$ref": "#/components/schemas/A", "allOf": []any{Object{"type": "string"}}}
	if err := convert(doc(s), "3.0"); err != nil || len(array(s["allOf"])) != 2 {
		t.Errorf("discarded allOf: %v %v", s, err)
	}
}

func TestStorageWireIsolation(t *testing.T) {
	const pkg = "example.org/storage"
	money := Selector{Package: pkg, Name: "Money"}
	flag := Selector{Package: pkg, Name: "Optional"}
	schema := Object{"type": "string", "pattern": "^[0-9]+[.][0-9]{2}$"}
	cache := new(Cache)
	b := New().Dir("testdata/storage").Strict(true).Cache(cache).
		WireType(money, schema).
		WireType(flag, Object{"anyOf": []Object{{"type": "string"}, {"type": "null"}}})
	schema["type"] = "integer"
	first, issues, err := b.Build(t.Context())
	if err != nil || len(issues) != 0 {
		t.Fatal(err, issues)
	}
	doc, err := Decode(first)
	if err != nil {
		t.Fatal(err)
	}
	routes := object(doc["paths"])
	if len(routes) != 2 || routes["/wire"] == nil || routes["/fx"] == nil {
		t.Fatal(routes)
	}
	props := object(object(object(object(doc["components"])["schemas"])["InvoiceSummary"])["properties"])
	for key, format := range map[string]string{"price": "string", "amount": "string", "address": "string", "guid": "string", "alternate": "string", "signed": "string", "large": "string"} {
		if object(props[key])["type"] != format {
			t.Errorf("%s: %v", key, props[key])
		}
	}
	for _, key := range []string{"balance", "bytes", "flag"} {
		if len(array(object(props[key])["anyOf"])) != 2 {
			t.Errorf("%s: %v", key, props[key])
		}
	}
	if _, issues, err := New().Dir("testdata/storage").Strict(true).Cache(cache).Build(t.Context()); err == nil || len(issues) == 0 || cache.Hits() != 0 {
		t.Fatal("unconfigured caller reused explicit codecs", issues, err)
	}
	for _, bad := range []*Builder{
		New().WireType(Selector{}, schema), New().WireType(money, nil),
		New().WireType(money, schema).WireType(money, schema),
		New().WireType(flag, Object{"invalid": make(chan int)}),
		New().WireType(Selector{Package: pkg, Receiver: "Controller", Name: "Get"}, schema),
	} {
		if _, _, err := bad.Build(t.Context()); err == nil {
			t.Fatal("accepted invalid wire mapper")
		}
	}
}

func TestRouteIdentityCollisions(t *testing.T) {
	const intro = `import "net/http"
 func serve(w http.ResponseWriter,r *http.Request){w.WriteHeader(204)}
 func bind(){
 `
	keys := []string{"/item", "/item/", "/Item", "/item/id", "/itemId", "/item//id", "/literal"}
	build := func(paths []string) map[string]string {
		source := intro
		for _, path := range paths {
			source += "http.HandleFunc(\"GET " + path + "\",serve)\n"
		}
		doc := mustBuild(t, fixture(t, source+"}").Strict(true))
		ops := map[string]string{}
		seen := map[string]bool{}
		for path, entry := range object(doc["paths"]) {
			id := str(object(object(entry)["get"])["operationId"])
			if id == "" || seen[strings.ToLower(id)] {
				t.Fatal("operation collision", path, id)
			}
			seen[strings.ToLower(id)] = true
			ops[path] = id
		}
		return ops
	}
	a := build(keys)
	if len(a) != len(keys) || a["/literal"] != "getLiteral" {
		t.Fatal(a)
	}
	slices.Reverse(keys)
	b := build(keys)
	if !maps.Equal(a, b) {
		t.Fatal(a, b)
	}
}
func TestInvalidAdapterArguments(t *testing.T) {
	symbol := Selector{Package: "example.org/api", Name: "route"}
	for _, a := range []Adapter{
		{Symbol: symbol, Action: Respond, Status: "700"},
		{Symbol: symbol, Action: Respond, Status: "two"},
		{Symbol: symbol, Action: Bind, Media: "invalid mime"},
	} {
		if _, _, err := New().Dir("testdata/http").Adapters(a).Build(t.Context()); err == nil {
			t.Error("accepted", a)
		}
	}
	b := fixture(t, `import "net/http"
 func route(path string,h http.HandlerFunc){}
 func register(){route("/outside",func(w http.ResponseWriter,r *http.Request){w.WriteHeader(201)})}`)
	a := Adapter{Symbol: symbol, Action: Register, Path: 0, Method: "GET", Handler: 2}
	if data, issues, err := b.Adapters(a).Build(t.Context()); err == nil || data != nil || len(issues) == 0 || issues[0].Code != "ADAPTER" {
		t.Fatal(err, issues)
	}
}

func TestStringTagWireKinds(t *testing.T) {
	b := fixture(t, "import(\"encoding/json\";\"net/http\")\n"+
		"type N int\ntype Sample struct{"+
		"A []int `json:\"a,string\"`;B map[string]int `json:\"b,string\"`;C struct{X int} `json:\"c,string\"`;"+
		"D *N `json:\"d,string\"`;E **N `json:\"e,string\"`;F bool `json:\"f,string\"`;G string `json:\"g,string\"`;H [2]int `json:\"h,string\"`}\n"+
		`func routes(){http.HandleFunc("GET /example",func(w http.ResponseWriter,r *http.Request){json.NewEncoder(w).Encode(Sample{})})}`)
	schemas := object(object(mustBuild(t, b)["components"])["schemas"])
	props := object(object(schemas["Sample"])["properties"])
	for name, want := range map[string]string{"a": "array", "b": "object", "c": "object", "d": "string", "e": "integer", "f": "string", "g": "string", "h": "array"} {
		s := object(props[name])
		if alternatives := array(s["anyOf"]); len(alternatives) > 0 {
			s = object(alternatives[0])
		}
		if ref := str(s["$ref"]); ref != "" {
			s = object(schemas[strings.TrimPrefix(ref, "#/components/schemas/")])
		}
		if s["type"] != want {
			t.Errorf("%s: %v, expected %s", name, s, want)
		}
	}
}

func TestRuleWireConflict(t *testing.T) {
	b := New().Dir("testdata/groups").Rules(Rule{Name: "children are arrays", Field: "Children", Apply: func(_ context.Context, f *Field) error {
		if !f.Input {
			f.Nullable = false
		}
		return nil
	}})
	_, issues, err := b.Build(t.Context())
	if err != nil || len(issues) != 1 || issues[0].Code != "WIRE_NULL" || issues[0].Operation != "GET /broken" {
		t.Fatal(err, issues)
	}
	if _, _, err = b.Strict(true).Build(t.Context()); err == nil {
		t.Fatal("accepted proven conflict")
	}
}
