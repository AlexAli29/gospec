package gospec

import (
	"context"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExactRoot(t *testing.T) {
	b := fixture(t, `import "net/http"
func routes(){http.HandleFunc("GET /{$}",func(w http.ResponseWriter,r *http.Request){w.WriteHeader(204)})}`)
	doc := mustBuild(t, b)
	if object(doc["paths"])["/"] == nil {
		t.Fatal(doc["paths"])
	}
}
func TestRejectInvalidIdentity(t *testing.T) {
	doc := []byte(`{"openapi":"3.1.2","info":{"title":"Example","version":"2"},"paths":{"/":{"get":{"operationId":{},"responses":{"200":{"description":"ok"}}}}}}`)
	if Validate(doc) == nil {
		t.Fatal("object-valued operationId accepted")
	}
}
func TestUnknownMarshaler(t *testing.T) {
	b := fixture(t, `import ("net/http";"encoding/json")
type Currency struct{Value int}
func (*Currency)MarshalJSON()([]byte,error){return []byte("123"),nil}
func routes(){http.HandleFunc("GET /price",func(w http.ResponseWriter,r *http.Request){json.NewEncoder(w).Encode(&Currency{})})}`)
	_, issues, err := b.Strict(true).Build(context.Background())
	if err == nil || len(issues) == 0 || issues[0].Code != "CUSTOM_CODEC" {
		t.Fatal(issues, err)
	}
}
func TestNamesAndFields(t *testing.T) {
	for name, want := range map[string]bool{"": false, "$": true, "!~-": true, "a,b": false, "a\\b": false, ".ä /": true} {
		if validTag(name) != want {
			t.Fatal(name)
		}
	}
	if sanitize("") != "Value" || sanitize("1foo") != "T1foo" {
		t.Fatal("unstable leading characters")
	}
	for typ, want := range map[types.Type]string{
		types.NewPointer(types.Typ[types.Int]):                      "Ptrint",
		types.NewSlice(types.Typ[types.String]):                     "Liststring",
		types.NewMap(types.Typ[types.String], types.Typ[types.Int]): "Value",
	} {
		if !strings.HasPrefix(short(typ), want) {
			t.Fatal(short(typ))
		}
	}
	b := New().Dir("testdata/http").Rules(Rule{Name: "duplicate", Apply: func(_ context.Context, f *Field) error { f.Name = "same"; return nil }})
	b.Dir("integration/gin")
	if _, _, err := b.Build(context.Background()); err == nil || !strings.Contains(err.Error(), "DUPLICATE_FIELD") {
		t.Fatal(err)
	}
}
func TestBrokenModuleRemainsReadOnly(t *testing.T) {
	b := fixture(t, "import _ \"github.com/go-chi/chi/v5\"")
	path := filepath.Join(b.dir, "go.mod")
	mod := "module example.org/api\ngo 1.26.0\nrequire github.com/go-chi/chi/v5 v5.5.0\n"
	if err := os.WriteFile(path, []byte(mod), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.Strict(true).Build(context.Background()); err == nil {
		t.Fatal("missing sum was not diagnosed")
	}
	if _, err := os.Stat(filepath.Join(b.dir, "go.sum")); !os.IsNotExist(err) {
		t.Fatal("unexpected go.sum", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || string(raw) != mod {
		t.Fatal("module changed", err)
	}
}
func TestXMLNames(t *testing.T) {
	b := fixture(t, "import(\"encoding/xml\";\"net/http\")\n"+
		"type Location struct{URL string `xml:\"loc\"`}\ntype Index struct{XMLName xml.Name `xml:\"urlset\"`;NS string `xml:\"xmlns,attr\"`;Rows []Location `xml:\"url\"`}\n"+
		`func routes(){http.HandleFunc("GET /sitemap.xml",func(w http.ResponseWriter,r *http.Request){xml.NewEncoder(w).Encode(Index{})})}`)
	doc := mustBuild(t, b)
	schemas := object(object(doc["components"])["schemas"])
	model := object(schemas["IndexXML"])
	props := object(model["properties"])
	if len(props) != 2 || object(model["xml"])["name"] != "urlset" || object(object(props["xmlns"])["xml"])["attribute"] != true || object(props["url"])["type"] != "array" {
		t.Fatal(schemas)
	}
}

func TestMarshalProvenance(t *testing.T) {
	b := fixture(t, `import("net/http";"encoding/json";"io")
 type Input struct{Value bool}
 type Reply struct{Count int}
 func handler(w http.ResponseWriter,r *http.Request){
 var data Input
 raw,err:=io.ReadAll(r.Body)
 if err!=nil{http.Error(w,"read",400);return}
 if json.Unmarshal(raw,&data)!=nil{http.Error(w,"invalid",400);return}
 json.Marshal("unused")
 encoded,err:=json.Marshal(&Reply{Count:3})
 if err!=nil{http.Error(w,"encode",500);return}
 w.WriteHeader(202)
 w.Write(encoded)
 }
 func routes(){http.HandleFunc("POST /",handler)}
 `)
	doc := mustBuild(t, b)
	op := object(object(object(doc["paths"])["/"])["post"])
	if op["requestBody"] == nil || len(object(op["responses"])) != 3 {
		t.Fatal(op)
	}
	res := object(object(op["responses"])["202"])
	if object(object(object(res["content"])[jsonMedia])["schema"])["$ref"] != "#/components/schemas/Reply" {
		t.Fatal(res)
	}
}
func TestParameterBinders(t *testing.T) {
	for _, dir := range []string{"testdata/validation", "testdata/codecs"} {
		b := New().Dir(dir).Packages(".")
		raw, issues, err := b.Build(context.Background())
		if err != nil {
			t.Fatal(err, issues)
		}
		doc, err := Decode(raw)
		if err != nil {
			t.Fatal(err)
		}
		paths := object(doc["paths"])
		if strings.HasSuffix(dir, "validation") {
			if len(issues) != 1 || issues[0].Code != "VALIDATION" {
				t.Fatal(issues)
			}
			for _, path := range []string{"/form", "/schema"} {
				params := array(object(object(paths[path])["get"])["parameters"])
				if len(params) != 2 || object(params[0])["required"] != true || object(params[1])["explode"] != true {
					t.Fatal(params)
				}
			}
		} else {
			if len(issues) > 0 {
				t.Fatal(issues)
			}
			for _, path := range []string{"/msgpack", "/proto"} {
				op := object(object(paths[path])["post"])
				for _, body := range []Object{object(op["requestBody"]), object(object(op["responses"])["201"])} {
					if len(object(body["content"])) != 1 {
						t.Fatal(body)
					}
					for _, item := range object(body["content"]) {
						if object(object(item)["schema"])["format"] != "binary" {
							t.Fatal(body)
						}
					}
				}
			}
		}
	}
}
