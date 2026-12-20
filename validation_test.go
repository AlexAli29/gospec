package gospec

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMapAndEnumConstraints(t *testing.T) {
	b := fixture(t, "import(\"net/http\";\"encoding/json\")\ntype Body struct{"+
		"Labels map[string]int `json:\"labels\" validate:\"required,dive,keys,oneof='red flag' active,endkeys,gte=1\"`;"+
		"Count int `json:\"count\" validate:\"oneof=-1 0 1\"`;"+
		"Mode string `json:\"mode\" validate:\"omitempty,oneof=blue gray\"`;"+
		"Lookup map[uint32]string `json:\"lookup\" validate:\"required\"` }\n"+
		`func setup(){http.HandleFunc("POST /",func(w http.ResponseWriter,r *http.Request){var v Body;json.NewDecoder(r.Body).Decode(&v);w.WriteHeader(204)})}`)
	doc := mustBuild(t, b)
	props := object(object(object(object(doc["components"])["schemas"])["Body"])["properties"])
	labels := object(props["labels"])
	if values := array(object(labels["propertyNames"])["enum"]); len(values) != 2 || values[0] != "red flag" || values[1] != "active" {
		t.Fatal(labels)
	}
	if n := object(labels["additionalProperties"])["minimum"]; n == nil {
		t.Fatal(labels)
	}
	counts := array(object(props["count"])["enum"])
	if len(counts) != 3 || str(counts[1]) != "" || counts[0].(json.Number).String() != "-1" {
		t.Fatal(counts)
	}
	if choices := array(object(props["mode"])["enum"]); len(choices) != 3 || choices[2] != "" {
		t.Fatal(choices)
	}
	if pattern := str(object(object(props["lookup"])["propertyNames"])["pattern"]); pattern == "" || strings.Contains(pattern, "-?") {
		t.Fatal(props)
	}
	if _, _, err := b.Dialect("3.0.4").Strict(true).Build(t.Context()); err == nil || !strings.Contains(err.Error(), "propertyNames") {
		t.Fatal(err)
	}
}
func TestUnsupportedMapKey(t *testing.T) {
	b := fixture(t, `import("net/http";"encoding/json")
 type Reply struct{Flags map[bool]int}
 func setup(){http.HandleFunc("GET /",func(w http.ResponseWriter,r *http.Request){json.NewEncoder(w).Encode(Reply{})})}`)
	if _, issues, err := b.Strict(true).Build(t.Context()); err == nil || len(issues) != 1 || issues[0].Code != "MAP_KEY" {
		t.Fatal(err, issues)
	}
}
