package gospec

import (
	"context"
	"encoding/json"
	"github.com/AlexAli29/gospec/testdata/groups"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestE03ThroughE05(t *testing.T) {
	for _, bad := range []bool{false, true} {
		server := httptest.NewServer(http.HandlerFunc(groups.Save))
		if bad {
			server.Close()
			server = httptest.NewServer(http.HandlerFunc(groups.Broken))
		}
		res, err := http.Post(server.URL, "application/json", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(res.Body)
		res.Body.Close()
		server.Close()
		if err != nil || strings.Contains(string(raw), `"children":null`) != bad || strings.Contains(string(raw), `"children":[]`) == bad {
			t.Fatal(string(raw), err)
		}
	}
	b := New().Dir("testdata/groups").Requests(RequiredByDefault(false), NullablePointers(true)).Responses(RequiredByDefault(true), RespectOmitEmpty(true), NullablePointers(true), NullableSlices(false), NullableMaps(false)).ValidationTags("binding", "validate")
	data, issues, err := b.Build(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var doc Object
	if err = json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	schemas := doc["components"].(Object)["schemas"].(Object)
	in, out := schemas["ProductGroupInput"].(Object), schemas["ProductGroupOutput"].(Object)
	if in["required"] != nil || !reflect.DeepEqual(out["required"], []any{"children", "id", "parentId", "storeId"}) {
		t.Fatal(in, out)
	}
	props := out["properties"].(Object)
	if props["note"].(Object)["type"] != "string" || props["parentId"].(Object)["anyOf"] == nil || props["children"].(Object)["items"].(Object)["$ref"] != "#/components/schemas/ProductGroupOutput" {
		t.Fatal(props)
	}
	if len(issues) != 1 || issues[0].Code != "WIRE_NULL" || !strings.Contains(issues[0].Message, "GET /broken") {
		t.Fatal(issues)
	}
}

func TestE01E02(t *testing.T) {
	cases := []string{"A; Name string", "Name string; A", "A; B", "*A", "A; B2", "A; C", "A; Dash string `json:\"-,\"`", "A `json:\"embedded\"`"}
	for _, fieldsText := range cases {
		t.Run(fieldsText, func(t *testing.T) {
			dir := t.TempDir()
			src := "package main\nimport(\"encoding/json\";\"os\";\"net/http\")\ntype A struct{Name int `binding:\"required\"`}\ntype B struct{Name bool}\ntype B2 struct{Other bool `json:\"Name\"`}\ntype C struct{ Name bool `json:\"other\"`}\ntype DTO struct{" + fieldsText + "}\nfunc handler(w http.ResponseWriter,r *http.Request){var d DTO;json.NewDecoder(r.Body).Decode(&d);json.NewEncoder(w).Encode(d)}\nfunc main(){http.HandleFunc(\"POST /\",handler);json.NewEncoder(os.Stdout).Encode(DTO{})}"
			for k, v := range map[string]string{"go.mod": "module example.org/diff\n\ngo 1.26.0\n", "main.go": src} {
				if err := os.WriteFile(filepath.Join(dir, k), []byte(v), 0600); err != nil {
					t.Fatal(err)
				}
			}
			raw, err := exec.Command("go", "-C", dir, "run", ".").Output()
			if err != nil {
				t.Fatal(err)
			}
			var wire, doc Object
			if err = json.Unmarshal(raw, &wire); err != nil {
				t.Fatal(err)
			}
			data, issues, err := New().Dir(dir).Build(context.Background())
			if err != nil || len(issues) > 0 {
				t.Fatal(err, issues)
			}
			if err = json.Unmarshal(data, &doc); err != nil {
				t.Fatal(err)
			}
			schemas := doc["components"].(Object)["schemas"].(Object)
			out := schemas["DTOOutput"].(Object)
			props := out["properties"].(Object)
			for k := range wire {
				if props[k] == nil {
					t.Fatal("lost key", k)
				}
			}
			if fieldsText == "*A" {
				if out["required"] != nil || props["Name"] == nil {
					t.Fatal(out)
				}
			} else if len(wire) != len(props) {
				t.Fatal(wire, props)
			}
			if strings.Contains(fieldsText, "Name string") {
				if schemas["DTOInput"].(Object)["required"] != nil || props["Name"].(Object)["type"] != "string" {
					t.Fatal(schemas)
				}
			}
		})
	}
}
