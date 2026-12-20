package gospec

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Conversion stops at the first unsupported construct. Visit object keys in
// lexical order so the diagnostic is reproducible across builds and formats.
func sortedKeys(o Object) []string {
	return slices.Sorted(maps.Keys(o))
}

func convert(doc Object, dialect string) error {
	switch dialect {
	case "", "3.1", "3.1.2":
		return nil
	case "3.2", "3.2.1":
		doc["openapi"] = "3.2.1"
		return nil
	case "3.0", "3.0.4":
		doc["openapi"] = "3.0.4"
	case "2", "2.0":
		delete(doc, "openapi")
		doc["swagger"] = "2.0"
	default:
		return fmt.Errorf("unknown dialect %q", dialect)
	}
	legacy := doc["swagger"] != nil
	var lower func(any) error
	lower = func(value any) error {
		if value == nil {
			return nil
		}
		s := object(value)
		if s == nil {
			return fmt.Errorf("non-object schema cannot be represented in %s", dialect)
		}
		// Unwrap the union first so its inner constraints follow the same rules.
		if variants := array(s["anyOf"]); len(variants) == 2 && object(variants[1])["type"] == "null" {
			base := object(variants[0])
			if legacy || base["type"] == nil || base["enum"] != nil || base["const"] != nil || len(object(variants[1])) != 1 {
				return fmt.Errorf("nullable reference or union has no enabled exact conversion to %s", dialect)
			}
			for _, key := range sortedKeys(s) {
				if key != "anyOf" && key != "description" && !strings.HasPrefix(key, "x-") {
					return fmt.Errorf("nullable union with sibling %s", key)
				}
			}
			for _, k := range sortedKeys(base) {
				if _, ok := s[k]; ok {
					return fmt.Errorf("overlapping nullable schema key %s", k)
				}
				s[k] = base[k]
			}
			s["nullable"] = true
			delete(s, "anyOf")
		}
		for _, key := range []string{"propertyNames", "patternProperties", "examples", "contains", "minContains", "maxContains", "prefixItems", "dependentRequired", "dependentSchemas", "unevaluatedProperties", "unevaluatedItems", "$defs", "$id", "$schema", "$dynamicRef", "$dynamicAnchor", "$anchor", "if", "then", "else", "contentMediaType", "contentSchema"} {
			if _, ok := s[key]; ok {
				return fmt.Errorf("%s cannot be represented in %s", key, dialect)
			}
		}
		if v, ok := s["const"]; ok {
			if v == nil || s["enum"] != nil {
				return fmt.Errorf("unsupported null or overlapping const")
			}
			s["enum"] = []any{v}
			delete(s, "const")
		}
		if encoding, ok := s["contentEncoding"]; ok {
			if encoding != "base64" || s["format"] != nil {
				return fmt.Errorf("unsupported or overlapping content encoding")
			}
			delete(s, "contentEncoding")
			s["format"] = "byte"
		}
		for _, k := range []string{"Minimum", "Maximum"} {
			if v, ok := s["exclusive"+k]; ok {
				if s[strings.ToLower(k)] != nil {
					return fmt.Errorf("overlapping exclusive bounds")
				}
				s[strings.ToLower(k)] = v
				s["exclusive"+k] = true
			}
		}
		if s["type"] == "null" || len(array(s["type"])) > 0 {
			return fmt.Errorf("unsupported type union in %s", dialect)
		}
		if legacy && (s["oneOf"] != nil || s["anyOf"] != nil || s["not"] != nil) {
			return fmt.Errorf("unsupported composition for Swagger 2")
		}
		if ref := str(s["$ref"]); ref != "" {
			if legacy {
				ref = strings.Replace(ref, "#/components/schemas/", "#/definitions/", 1)
			}
			if len(s) > 1 {
				delete(s, "$ref")
				s["allOf"] = append(array(s["allOf"]), Object{"$ref": ref})
			} else {
				s["$ref"] = ref
			}
		}
		props := object(s["properties"])
		for _, name := range sortedKeys(props) {
			if err := lower(props[name]); err != nil {
				return err
			}
		}
		for _, k := range []string{"items", "additionalProperties", "not"} {
			if _, ok := s[k].(bool); ok && k == "additionalProperties" {
				continue
			}
			if err := lower(s[k]); err != nil {
				return err
			}
		}
		for _, k := range []string{"oneOf", "anyOf", "allOf"} {
			for _, v := range array(s[k]) {
				if err := lower(v); err != nil {
					return err
				}
			}
		}
		return nil
	}
	components := object(doc["components"])
	defs := object(components["schemas"])
	for _, name := range sortedKeys(defs) {
		if err := lower(defs[name]); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	if legacy {
		if len(components) > 1 {
			return fmt.Errorf("additional components require explicit Swagger mappings")
		}
		delete(doc, "components")
		doc["definitions"] = defs
	}
	paths := object(doc["paths"])
	for _, path := range sortedKeys(paths) {
		item := object(paths[path])
		for _, method := range sortedKeys(item) {
			if !isMethod(strings.ToUpper(method)) {
				continue
			}
			op := object(item[method])
			if legacy && op["servers"] != nil {
				return fmt.Errorf("operation-level host constraints cannot be represented in Swagger 2")
			}
			for _, q := range array(op["parameters"]) {
				param := object(q)
				schema := object(param["schema"])
				if err := lower(param["schema"]); err != nil {
					return err
				}
				if legacy {
					if param["in"] == "cookie" {
						return fmt.Errorf("cookie not representable in Swagger 2")
					}
					for k, v := range schema {
						param[k] = v
					}
					delete(param, "schema")
				}
			}
			translate := func(o Object, key string) error {
				content := object(o["content"])
				if legacy && len(content) > 1 {
					return fmt.Errorf("multiple media representations in Swagger 2")
				}
				for _, m := range sortedKeys(content) {
					val := object(content[m])
					schema := object(val["schema"])
					if err := lower(val["schema"]); err != nil {
						return err
					}
					if legacy {
						if prev := array(op[key]); len(prev) > 0 && prev[0] != m {
							return fmt.Errorf("mixed media in Swagger 2")
						}
						op[key] = []any{m}
						delete(o, "content")
						o["schema"] = schema
					}
				}
				return nil
			}
			if req := object(op["requestBody"]); req != nil {
				if err := translate(req, "consumes"); err != nil {
					return err
				}
				if legacy {
					req["name"] = "body"
					req["in"] = "body"
					op["parameters"] = append(array(op["parameters"]), req)
					delete(op, "requestBody")
				}
			}
			responses := object(op["responses"])
			for _, code := range sortedKeys(responses) {
				r := object(responses[code])
				if err := translate(r, "produces"); err != nil {
					return err
				}
				if legacy {
					for _, h := range object(r["headers"]) {
						header := object(h)
						for k, v := range object(header["schema"]) {
							header[k] = v
						}
						delete(header, "schema")
					}
				}
			}
		}
	}
	return nil
}
