package gospec

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

func TestE13YAMLNumbers(t *testing.T) {
	b := New().Dir("testdata/http").Plugins(Plugin{Name: "large integer examples", Apply: func(ctx context.Context, doc Object) error {
		doc["x-integer-boundaries"] = []any{json.Number("9007199254740993"), json.Number("-9223372036854775808"), json.Number("18446744073709551615"), json.Number("1.0000000000000000001")}
		return nil
	}})
	expected := mustBuild(t, b)
	raw, issues, err := b.Format("yaml").Build(t.Context())
	if err != nil {
		t.Fatal(err, issues)
	}
	actual, err := Decode(raw)
	if err != nil || !reflect.DeepEqual(expected, actual) {
		t.Fatalf("JSON %v YAML %v, err %v", expected["x-integer-boundaries"], actual["x-integer-boundaries"], err)
	}
}

func TestOmittedOuterPointer(t *testing.T) {
	doc := mustBuild(t, New().Dir("testdata/boundaries").Strict(true))
	model := object(object(object(doc["components"])["schemas"])["CatalogItem"])
	props := object(model["properties"])
	for _, key := range []string{"label", "parent"} {
		if object(props[key])["anyOf"] == nil {
			t.Fatal("missing null alternative for", key, props[key])
		}
	}
	if object(props["note"])["anyOf"] != nil {
		t.Fatal(props["note"])
	}
	required := map[string]bool{}
	for _, key := range array(model["required"]) {
		required[str(key)] = true
	}
	if required["label"] || required["note"] || !required["parent"] || !required["required"] {
		t.Fatal(required)
	}
}
