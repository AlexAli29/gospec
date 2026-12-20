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

func TestCodecTagOptions(t *testing.T) {
	// Use the active standard library as the reference for both toolchains.
	for _, raw := range []string{"name,format:'2006,01',omitzero", "name,case:ignore,omitzero", "name,format:'a\\'b',omitempty", "name,case:strict,,omitempty", "x,format:hex", "abc\\def,omitempty", "'abc',omitempty", "a\x00b,omitzero", "!-/~", ",string", "-,", "-", "field,0x,omitzero", "z,field2_β,omitempty", "a,format:'unterminated"} {
		tag := reflect.StructTag("json:" + strconv.Quote(raw))
		typ := reflect.StructOf([]reflect.StructField{{Name: "Value", Type: reflect.TypeFor[string](), Tag: tag}})
		selected := fields(types.NewStruct([]*types.Var{types.NewField(token.NoPos, nil, "Value", types.Typ[types.String], false)}, []string{string(tag)}))
		for _, text := range []string{"", "visible"} {
			value := reflect.New(typ)
			value.Elem().Field(0).SetString(text)
			bytes, err := json.Marshal(value.Interface())
			if len(selected) == 1 && selected[0].formatted {
				if err == nil || !strings.Contains(err.Error(), "unsupported `format`") {
					t.Fatalf("expected an unsupported format, got %v", err)
				}
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			var actual map[string]json.RawMessage
			if err = json.Unmarshal(bytes, &actual); err != nil {
				t.Fatal(err)
			}
			omitted := len(selected) == 0 || text == "" && (selected[0].zero || selected[0].empty)
			if omitted != (len(actual) == 0) || !omitted && actual[selected[0].name] == nil {
				t.Errorf("tag %q produced %s, selection %+v", raw, bytes, selected)
			}
		}
	}
}

func TestUnsupportedTagFormat(t *testing.T) {
	b := fixture(t, "import (\"net/http\";\"encoding/json\")\ntype Record struct{ Label string `json:\"label,format:hex\"` }\nfunc setup(){http.HandleFunc(\"GET /\",func(w http.ResponseWriter,r *http.Request){json.NewEncoder(w).Encode(Record{})})}")
	_, issues, err := b.Strict(true).Build(t.Context())
	if jsonV2 {
		if err == nil || len(issues) != 1 || issues[0].Code != "JSON_FORMAT" {
			t.Fatal(err, issues)
		}
	} else if err != nil || len(issues) != 0 {
		t.Fatal(err, issues)
	}
}
