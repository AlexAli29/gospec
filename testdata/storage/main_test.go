package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AlexAli29/gospec"
)

func TestBoundary(t *testing.T) {
	app := httptest.NewServer(router())
	defer app.Close()
	for _, path := range []string{"/fx", "/wire"} {
		for _, suffix := range []string{"", "?valid=1"} {
			res, err := http.Get(app.URL + path + suffix)
			if err != nil {
				t.Fatal(err)
			}
			var value map[string]any
			err = json.NewDecoder(res.Body).Decode(&value)
			res.Body.Close()
			if err != nil || res.StatusCode != 200 {
				t.Fatal(err, res.Status)
			}
			for field, want := range map[string]any{
				"large": "18446744073709551615", "signed": "-9007199254740993", "amount": "9007199254740993.75", "price": "9007199254740993.75", "time": "2024-02-29T23:59:00+03:00", "bytes": "AAH/", "address": "2001:db8::1", "delay": float64(1e9),
			} {
				if value[field] != want {
					t.Fatal(field, value[field], want)
				}
			}
			if value["guid"] != value["alternate"] || value["guid"] == nil || value["raw"].(map[string]any)["ready"] != true {
				t.Fatal(value)
			}
			if value["discount"].(map[string]any)["Valid"] != (suffix != "") {
				t.Fatal(value)
			}
			if (value["invoice"].(map[string]any)["note"] == nil) != (suffix == "") || (value["balance"] == nil) != (suffix == "") || (value["flag"] == nil) != (suffix == "") {
				t.Fatal(value)
			}
		}
	}
	b := gospec.New().Dir(".").Strict(true)
	if _, issues, err := b.Build(t.Context()); err == nil || len(issues) == 0 {
		t.Fatal("custom marshaler went unnoticed")
	}
	b.WireType(gospec.TypeOf[Money](), gospec.Object{"type": "string", "pattern": "^-?[0-9]+[.][0-9]{2}$"})
	b.WireType(gospec.TypeOf[Optional](), gospec.Object{"anyOf": []gospec.Object{{"type": "string"}, {"type": "null"}}})
	raw, issues, err := b.Build(t.Context())
	if err != nil || len(issues) > 0 {
		t.Fatal(err, issues)
	}
	doc, err := gospec.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	paths := doc["paths"].(gospec.Object)
	if len(paths) != 2 || paths["/fx"] == nil || paths["/wire"] == nil {
		t.Fatal(paths)
	}
	schemas := doc["components"].(gospec.Object)["schemas"].(gospec.Object)
	properties := schemas["InvoiceSummary"].(gospec.Object)["properties"].(gospec.Object)
	if properties["balance"].(gospec.Object)["anyOf"] == nil || properties["price"].(gospec.Object)["pattern"] == nil || properties["large"].(gospec.Object)["type"] != "string" || properties["guid"].(gospec.Object)["format"] != "uuid" || properties["bytes"].(gospec.Object)["anyOf"] == nil {
		t.Fatal(properties)
	}
}
