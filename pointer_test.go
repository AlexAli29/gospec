package gospec

import "testing"

func TestPointerGrammar(t *testing.T) {
	doc := Object{"bad~2": "literal", "bad~": "trailing", "a": []any{"value"}}
	for _, ref := range []string{"#/bad~2", "#/bad~", "#/a/00", "#/a/+0", "#/a/-0"} {
		if _, ok := pointer(doc, ref); ok {
			t.Errorf("accepted malformed JSON pointer %q", ref)
		}
	}
	if v, ok := pointer(doc, "#/bad~02"); !ok || v != "literal" {
		t.Fatal(v, ok)
	}
}
func TestEscapedAndReservedProperties(t *testing.T) {
	doc := []byte(`{"openapi":"3.1.2","info":{"title":"edge","version":"1"},"paths":{},"components":{"schemas":{"Example":{"type":"object","properties":{"$ref":{"type":"integer"},"required":{"type":"boolean"},"a/b~c":{"type":"string"},"space name":{"$ref":"#/components/schemas/Example/properties/a~1b~0c"},"1x":{"$ref":"#/components/schemas/Example/properties/space%20name"}}}}}}`)
	if err := Validate(doc); err != nil {
		t.Fatal(err)
	}
}
