package gospec

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func fixture(t *testing.T, source string) *Builder {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string]string{"go.mod": "module example.org/api\n\ngo 1.26.0\n", "api.go": "package api\n" + source} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return New().Dir(dir)
}
func mustBuild(t *testing.T, b *Builder) Object {
	t.Helper()
	raw, issues, err := b.Build(context.Background())
	if err != nil || len(issues) > 0 {
		t.Fatalf("%v %v", issues, err)
	}
	doc, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}
func TestAdapter(t *testing.T) {
	b := fixture(t, `
type Context struct{}
func (Context) Take(v any){}
func (Context) Send(v any,n int){}
func (Context) Find(name string)string{return ""}
func divide(f func(Context))func(Context){return f}
func attach(f func(Context),path string){}
type Data struct{ Value string }
func routes(){attach(divide(func(c Context){
 var d Data
 c.Take(&d)
 d.Value=c.Find("q")
 c.Send(d,202)
}),"/search")}
`)
	sel := func(recv, name string) Selector { return Selector{"example.org/api", recv, name} }
	b.Adapters(
		Adapter{Symbol: sel("", "attach"), Action: Register, Method: "POST", Path: 1, Handler: 0},
		Adapter{Symbol: sel("", "divide"), Action: Wrap},
		Adapter{Symbol: sel("Context", "Take"), Action: Bind, Media: jsonMedia},
		Adapter{Symbol: sel("Context", "Find"), Action: Getter, In: "query"},
		Adapter{Symbol: sel("Context", "Send"), Action: Respond, Code: 1, Body: 0},
	)
	doc := mustBuild(t, b)
	op := object(object(object(doc["paths"])["/search"])["post"])
	if op["requestBody"] == nil || object(op["responses"])["202"] == nil || len(array(op["parameters"])) != 1 {
		t.Fatal(op)
	}
	for _, a := range []Adapter{{}, {Symbol: sel("", "bad"), Action: Getter}, {Symbol: sel("", "bad"), Action: Action("missing")}, {Symbol: sel("", "x"), Action: Register, Method: "X"}} {
		if _, _, err := New().Adapters(a).Build(context.Background()); err == nil {
			t.Fatal(a)
		}
	}
	if got := Method[*http.ServeMux]("HandleFunc", (*http.ServeMux).HandleFunc); got != (Selector{"net/http", "ServeMux", "HandleFunc"}) {
		t.Fatal(got)
	}
	if Method[*http.ServeMux]("HandleFunc", fmt.Println) != (Selector{}) {
		t.Fatal("invalid method")
	}
}
func TestPolicies(t *testing.T) {
	b := New().Dir("testdata/http").Alias("github.com/AlexAli29/gospec/testdata/http", "Result", "Reply")
	doc := mustBuild(t, b)
	if object(object(doc["components"])["schemas"])["Reply"] == nil {
		t.Fatal(doc)
	}
	var order []string
	log := func(name string) func(context.Context, *Field) error {
		return func(_ context.Context, f *Field) error {
			if f.Name == "code" {
				order = append(order, name)
			}
			return nil
		}
	}
	b.Rules(Rule{Name: "field", Field: "Code", Apply: log("field")}, Rule{Name: "base", Apply: log("base")}, Rule{Name: "op", Operation: "POST /items/{id}", Apply: log("op")}, Rule{Name: "package", Package: "github.com/AlexAli29/gospec/testdata/http", Apply: log("package")}, Rule{Name: "type", Type: "Result", Apply: log("type")})
	mustBuild(t, b)
	if strings.Join(order, " ") != "base package type op field" {
		t.Fatal(order)
	}
	logEntries, err := b.Explain(context.Background(), "Result.code")
	if err != nil || len(logEntries) != 1 {
		t.Fatal(logEntries, err)
	}
	b.Rules(Rule{Name: "failure", Apply: func(context.Context, *Field) error { return errors.New("rejected") }})
	if _, _, err := b.Build(context.Background()); err == nil || !strings.Contains(err.Error(), "failure") {
		t.Fatal(err)
	}
}
func TestValidationTags(t *testing.T) {
	b := fixture(t, "import(\"net/http\";\"encoding/json\");type Form struct{"+
		"ID string `json:\"id\" validate:\"required,min=2,max=12\"`;"+
		"Score int `validate:\"required,gte=2,lte=4\"`;"+
		"Level float64 `validate:\"gt=2,lt=4\"`;"+
		"Tags []string `validate:\"required,len=2,dive,oneof=a b\"`;"+
		"Flags map[string]bool `validate:\"required,min=1,dive,required\"`;"+
		"Mode *string `validate:\"required\"`;"+
		"Contact string `validate:\"omitempty,email\"`;"+
		"Amount uint64 `json:\",string\"`;"+
		"Data []byte;Array [3]int; Hidden []string `json:\",omitzero\"`;Raw json.RawMessage; Value json.Number }\n"+
		`func routes(){http.HandleFunc("POST /",func(w http.ResponseWriter,r *http.Request){var f Form;json.NewDecoder(r.Body).Decode(&f);w.WriteHeader(204)})}`)
	doc := mustBuild(t, b.Requests(RespectOmitZero(true)))
	model := object(object(object(doc["components"])["schemas"])["Form"])
	props := object(model["properties"])
	for name, checks := range map[string]map[string]string{
		"id": {"minLength": "2", "maxLength": "12"}, "Score": {"minimum": "2", "maximum": "4"}, "Level": {"exclusiveMinimum": "2", "exclusiveMaximum": "4"},
		"Tags": {"minItems": "2", "maxItems": "2"}, "Mode": {"type": "string"}, "Flags": {"minProperties": "1"}, "Contact": {"format": "email"},
		"Array": {"minItems": "3"}, "Amount": {"type": "string"}, "Value": {"type": "number"},
	} {
		for k, v := range checks {
			if fmt.Sprint(object(props[name])[k]) != v {
				t.Error(name, k, props[name])
			}
		}
	}
}

type shortWriter struct{}

func (shortWriter) Write([]byte) (int, error) { return 0, nil }
func TestOutputs(t *testing.T) {
	ctx := context.Background()
	file := filepath.Join(t.TempDir(), "nested", "doc.json")
	visits := 0
	b := New().Dir("testdata/http").Title("Demo").Version("2").Packages(".").BuildTags("demo").Tests(false).Metrics(func(m Metrics) { visits += m.Visits })
	if err := b.Generate(ctx); err == nil {
		t.Fatal("missing destination")
	}
	if err := b.Output(file).Generate(ctx); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err = b.Writer(&buf).Generate(ctx); err != nil || !bytes.Equal(raw, buf.Bytes()) || visits == 0 {
		t.Fatal(err, visits)
	}
	if err = b.Writer(shortWriter{}).Generate(ctx); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
	if err = b.Format("bad").Generate(ctx); err == nil {
		t.Fatal("invalid format")
	}
	if _, _, err := b.Packages("-bad").Build(ctx); err == nil {
		t.Fatal("flag injection")
	}
}
func TestBoundaries(t *testing.T) {
	ctx := context.Background()
	for _, b := range []*Builder{New().Dir("testdata/http").Limits(Limits{Steps: 1}), New().Dir("testdata/flow").Limits(Limits{Variants: 1}), New().Dir("testdata/flow").Limits(Limits{Depth: 1}), fixture(t, "import _ \"invalid.local/none\""), fixture(t, "func Empty(){}")} {
		if _, issues, err := b.Strict(true).Build(ctx); err == nil || len(issues) == 0 {
			t.Fatal(issues, err)
		}
	}
	for _, b := range []*Builder{New().Plugins(Plugin{}), New().Rules(Rule{})} {
		if _, _, err := b.Build(ctx); err == nil {
			t.Fatal("accepted invalid callback")
		}
	}
}
func TestConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	cache := new(Cache)
	for _, title := range []string{"alpha", "beta", "gamma"} {
		wg.Go(func() {
			data, _, err := New().Dir("testdata/http").Title(title).Cache(cache).Build(context.Background())
			if err != nil || !bytes.Contains(data, []byte(title)) {
				t.Error(err, title)
			}
		})
	}
	wg.Wait()
}
func TestContracts(t *testing.T) {
	b := fixture(t, `import("encoding/json";"net/http";"time")
type Metadata struct{*Metadata; hidden int; Hidden int `+"`json:\"-\"`"+`; Stamp time.Time; Delay time.Duration; UID uint64; Blobs [][]byte; Flex any; Vector [2]float64}
var prefix="/api/"
func routes(){
 var path=prefix+"groups/"
 if false {http.HandleFunc("GET /bad",read)}
 if true {http.HandleFunc("GET "+path+"{id}",read)}
 http.HandleFunc("GET /download",download)
}
func read(w http.ResponseWriter,r *http.Request){
 _=r.Header.Get("Token")
 _=r.Header.Get("token")
 _,_=r.Cookie("origin")
 _=r.FormValue("q")
 if r.Method=="GET"{w.WriteHeader(200);json.NewEncoder(w).Encode(Metadata{});return}
 w.WriteHeader(200);json.NewEncoder(w).Encode("other")
}
func download(w http.ResponseWriter,r *http.Request){w.Write([]byte("file"))}
`)
	doc := mustBuild(t, b)
	paths := object(doc["paths"])
	if len(paths) != 2 {
		t.Fatal(paths)
	}
	op := object(object(paths["/api/groups/{id}"])["get"])
	if len(array(op["parameters"])) != 4 {
		t.Fatal(op)
	}
	if object(object(object(doc["components"])["schemas"])["Metadata"])["properties"] == nil {
		t.Fatal(doc)
	}
	out := object(object(object(op["responses"])["200"])["content"])
	if len(array(object(object(out[jsonMedia])["schema"])["anyOf"])) != 2 {
		t.Fatal(out)
	}
}
func TestNonStatic(t *testing.T) {
	for _, pair := range [][2]string{{`r.Header.Get("x")`, "DYNAMIC_ROUTE"}, {`"GET service.test/path"`, "HOST"}} {
		b := fixture(t, `import "net/http";func mount(r *http.Request){http.HandleFunc(`+pair[0]+`,nil)}`)
		_, issues, err := b.Strict(true).Build(context.Background())
		if err == nil || len(issues) == 0 || issues[0].Code != pair[1] {
			t.Fatal(issues, err)
		}
	}
}
func TestOperationsCollision(t *testing.T) {
	b := fixture(t, `import "net/http";func mount(){for _,path:=range []string{"GET /","GET /"}{http.HandleFunc(path,handler)}};func handler(w http.ResponseWriter,r *http.Request){w.WriteHeader(204)}`)
	if _, _, err := b.Build(context.Background()); err == nil || !strings.Contains(err.Error(), "duplicate route") {
		t.Fatal(err)
	}
}
