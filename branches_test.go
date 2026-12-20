package gospec

import (
	"strings"
	"testing"
)

func TestE08CorrelatedBranches(t *testing.T) {
	b := fixture(t, `import("net/http";"encoding/json")
 type Success struct{Count int}
 type Pending struct{Token string}
 type Missing struct{Key string}
 type Invalid struct{Field string}
 func respond(w http.ResponseWriter, status int, v any){
  w.WriteHeader(status)
  json.NewEncoder(w).Encode(v)
 }
 func run(w http.ResponseWriter,r *http.Request){
  var status int
  var data any
  if r.Header.Get("X-Mode")=="sync"{
   status=201
   data=Success{}
  }else{
   status=202
   data=Pending{}
  }
  if r.URL.Query().Get("skip")=="id"{
   respond(w,400,Missing{})
   return
  }
  if r.URL.Query().Get("skip")=="invalid"{
   respond(w,400,Invalid{})
   return
  }
  respond(w,status,data)
 }
 func other(w http.ResponseWriter,r *http.Request){
  if r.URL.Query().Get("wait")!=""{w.WriteHeader(202)}
  json.NewEncoder(w).Encode(Success{})
 }
 func configure(){
  http.HandleFunc("GET /run",run)
  http.HandleFunc("GET /other",other)
 }`)
	doc := mustBuild(t, b)
	for path, want := range map[string]map[string]string{
		"/run":   {"201": "Success", "202": "Pending", "400": "errors"},
		"/other": {"200": "Success", "202": "Success"},
	} {
		responses := object(object(object(object(doc["paths"])[path])["get"])["responses"])
		if len(responses) != len(want) {
			t.Fatal(path, responses)
		}
		for code, name := range want {
			schema := object(object(object(object(responses[code])["content"])[jsonMedia])["schema"])
			if name == "errors" {
				variants := array(schema["anyOf"])
				if len(variants) != 2 || !strings.HasSuffix(str(object(variants[0])["$ref"]), "/Missing") || !strings.HasSuffix(str(object(variants[1])["$ref"]), "/Invalid") {
					t.Fatal(schema)
				}
			} else if schema["$ref"] != "#/components/schemas/"+name {
				t.Fatal(path, code, schema)
			}
		}
	}
	if _, issues, err := b.Limits(Limits{Variants: 1}).Strict(true).Build(t.Context()); err == nil || len(issues) == 0 || issues[0].Code != "LIMIT" {
		t.Fatal(err, issues)
	}
}
