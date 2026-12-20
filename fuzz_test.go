package gospec

import (
	"encoding/json"
	"go/token"
	"go/types"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func FuzzFields(f *testing.F) {
	f.Add("name", "name", true)
	f.Add("-", "-,", false)
	f.Add("", "child,omitempty", true)
	f.Fuzz(func(t *testing.T, left, right string, pointer bool) {
		if len(left)+len(right) > 512 {
			return
		}
		typ := types.Typ[types.String]
		field := func(name string, typ types.Type, embed bool) *types.Var {
			return types.NewField(token.NoPos, nil, name, typ, embed)
		}
		tag := func(s string) string { return "json:\"" + s + "\"" }
		inner := types.NewStruct([]*types.Var{field("Name", typ, false)}, []string{tag(left)})
		var base types.Type = types.NewNamed(types.NewTypeName(token.NoPos, nil, "Base", nil), inner, nil)
		if pointer {
			base = types.NewPointer(base)
		}
		a, b := field("Base", base, true), field("Value", typ, false)
		one := fields(types.NewStruct([]*types.Var{a, b}, []string{"", tag(right)}))
		two := fields(types.NewStruct([]*types.Var{b, a}, []string{tag(right), ""}))
		if !reflect.DeepEqual(one, two) {
			t.Fatal("selection depends on declaration order")
		}
		if len(one) == 2 && one[0].name == one[1].name {
			t.Fatal("duplicate field")
		}
	})
}
func FuzzPointer(f *testing.F) {
	f.Add("a/b~c")
	f.Add("")
	f.Fuzz(func(t *testing.T, key string) {
		if len(key) > 1024 {
			return
		}
		escaped := strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
		got, ok := pointer(Object{key: "value"}, "#/"+escaped)
		if !ok || got != "value" {
			t.Fatal(key, escaped)
		}
	})
}
func FuzzRoute(f *testing.F) {
	f.Add("/v1/", "/a/b/")
	f.Add("", "//api/{id}")
	f.Fuzz(func(t *testing.T, prefix, path string) {
		if len(prefix)+len(path) > 4096 {
			return
		}
		joined := joinPath(prefix, path)
		if prefix == "" && joined != path {
			t.Fatal(joined)
		}
		if !strings.HasSuffix(joined, strings.TrimPrefix(path, "/")) {
			t.Fatal("route suffix lost")
		}
	})
}
func FuzzCache(f *testing.F) {
	f.Add("schema", byte(1))
	f.Fuzz(func(t *testing.T, s string, k byte) {
		if len(s) > 4096 {
			return
		}
		var cache Cache
		key := [32]byte{k}
		src := []byte(s)
		cache.put(key, src)
		if len(src) > 0 {
			src[0]++
		}
		if v := cache.get(key); string(v) != s {
			t.Fatal("mutable entry")
		}
		if cache.get([32]byte{k + 1}) != nil {
			t.Fatal("identity collision")
		}
	})
}

func FuzzParameters(f *testing.F) {
	f.Add("filter", "header", "required", true)
	f.Add("a[b]", "query", "min=1,max=4", false)
	f.Fuzz(func(t *testing.T, name, in, tag string, vector bool) {
		if len(name)+len(in)+len(tag) > 512 || name == "" {
			return
		}
		var typ types.Type = types.Typ[types.String]
		if vector {
			typ = types.NewSlice(typ)
		}
		v := types.NewField(token.NoPos, nil, "Value", typ, false)
		d := renderer{program: &program{config: New(), files: token.NewFileSet()}}
		q := d.parameter(param{name: name, field: v, in: in, tag: "validate:" + strconv.Quote(tag)})
		if q["name"] != name || q["in"] != in {
			t.Fatal(q)
		}
		if vector && (q["explode"] != (in != "header") || object(q["schema"])["type"] != "array") {
			t.Fatal(q)
		}
	})
}

func FuzzGraph(f *testing.F) {
	f.Add([]byte{0, 1, 2, 1, 0, 4})
	f.Add([]byte{1})
	f.Fuzz(func(t *testing.T, edges []byte) {
		if len(edges) < 1 || len(edges) > 48 {
			return
		}
		pkg := types.NewPackage("example.org/recursive", "graph")
		nodes := make([]*types.Named, len(edges))
		for i := range nodes {
			nodes[i] = types.NewNamed(types.NewTypeName(token.NoPos, pkg, "Node"+strconv.Itoa(i), nil), nil, nil)
		}
		for i, edge := range edges {
			var target types.Type = types.NewPointer(nodes[int(edge)%len(nodes)])
			if edge&1 != 0 {
				target = types.NewSlice(target)
			}
			nodes[i].SetUnderlying(types.NewStruct([]*types.Var{types.NewField(token.NoPos, pkg, "Child", target, false)}, nil))
		}
		p := &program{files: token.NewFileSet(), config: New(), routes: []*route{{responses: []payload{{typ: nodes[0]}}}}}
		d := renderer{program: p, schemas: Object{}}
		d.prepare()
		root := d.schema(nodes[0], false, false, "")
		if root["$ref"] != "#/components/schemas/Node0" || len(d.schemas) > len(edges) {
			t.Fatal(root)
		}
		raw, err := json.Marshal(Object{"openapi": "3.1.2", "info": Object{"title": "Graph", "version": "1"}, "paths": Object{}, "components": Object{"schemas": d.schemas}})
		if err != nil || Validate(raw) != nil {
			t.Fatal(err, Validate(raw))
		}
	})
}
func FuzzMerge(f *testing.F) {
	f.Add("string", "boolean", "integer")
	f.Add("one", "two", "one")
	f.Fuzz(func(t *testing.T, a, b, c string) {
		if len(a)+len(b)+len(c) > 1024 {
			return
		}
		model := func(v string) Object { return Object{"const": v} }
		joined := mergeVariants(mergeVariants(model(a), model(b)), model(c))
		if !reflect.DeepEqual(joined, mergeVariants(joined, model(b))) ||
			!reflect.DeepEqual(joined, mergeVariants(model(a), mergeVariants(model(b), model(c)))) {
			t.Fatal(joined)
		}
	})
}
func FuzzSerialization(f *testing.F) {
	f.Add("field", "omitempty", true)
	f.Add("a.b", "omitzero", false)
	f.Add("name", "format:hex", false)
	f.Fuzz(func(t *testing.T, key, opt string, empty bool) {
		if len(key)+len(opt) > 128 {
			return
		}
		tag := reflect.StructTag("json:" + strconv.Quote(key+","+opt))
		v := reflect.New(reflect.StructOf([]reflect.StructField{{Name: "Value", Type: reflect.TypeFor[string](), Tag: tag}}))
		if !empty {
			v.Elem().Field(0).SetString("value")
		}
		c := fields(types.NewStruct([]*types.Var{types.NewField(token.NoPos, nil, "Value", types.Typ[types.String], false)}, []string{string(tag)}))
		raw, err := json.Marshal(v.Interface())
		if len(c) == 1 && c[0].formatted {
			if err == nil || !strings.Contains(err.Error(), "unsupported `format`") {
				t.Fatal(tag, err)
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		var wire map[string]any
		if err = json.Unmarshal(raw, &wire); err != nil {
			t.Fatal(err)
		}

		if len(c) == 0 || empty && (c[0].empty || c[0].zero) {
			if len(wire) != 0 {
				t.Fatal(tag, string(raw))
			}
		} else if _, found := wire[c[0].name]; !found || len(wire) != 1 {
			t.Fatal(tag, string(raw))
		}
	})
}
