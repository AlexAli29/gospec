package gospec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Decode rejects duplicate keys before materializing objects.
func Decode(data []byte) (Object, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, fmt.Errorf("empty document")
	}
	if data[0] != '{' {
		var node yaml.Node
		dec := yaml.NewDecoder(bytes.NewReader(data))
		if err := dec.Decode(&node); err != nil {
			return nil, err
		}
		if err := dec.Decode(&yaml.Node{}); err != io.EOF {
			return nil, fmt.Errorf("expected a single YAML document")
		}
		doc, err := yamlValue(&node, 0)
		if err != nil {
			return nil, err
		}
		if object(doc) == nil {
			return nil, fmt.Errorf("expected document object")
		}
		data, err = json.Marshal(doc)
		if err != nil {
			return nil, err
		}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var read func(int) (any, error)
	read = func(depth int) (any, error) {
		if depth > 256 {
			return nil, fmt.Errorf("nesting limit exceeded")
		}
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch tok {
		case json.Delim('{'):
			o := Object{}
			for dec.More() {
				k, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, ok := k.(string)
				if !ok {
					return nil, fmt.Errorf("invalid key")
				}
				if _, exists := o[key]; exists {
					return nil, fmt.Errorf("duplicate key %q", key)
				}
				v, err := read(depth + 1)
				if err != nil {
					return nil, err
				}
				o[key] = v
			}
			_, err = dec.Token()
			return o, err
		case json.Delim('['):
			a := []any{}
			for dec.More() {
				v, err := read(depth + 1)
				if err != nil {
					return nil, err
				}
				a = append(a, v)
			}
			_, err = dec.Token()
			return a, err
		}
		return tok, nil
	}
	root, err := read(0)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing document data")
	}
	doc, ok := root.(Object)
	if !ok {
		return nil, fmt.Errorf("expected document object")
	}
	return doc, nil
}
func object(v any) Object { o, _ := v.(Object); return o }
func str(v any) string    { s, _ := v.(string); return s }
func array(v any) []any   { a, _ := v.([]any); return a }
func pointer(root Object, ref string) (any, bool) {
	if ref == "#" {
		return root, true
	}
	if !strings.HasPrefix(ref, "#/") {
		return nil, false
	}
	var node any = root
	for _, seg := range strings.Split(ref[2:], "/") {
		for i := 0; i < len(seg); i++ {
			if seg[i] == '~' {
				if i+1 == len(seg) || (seg[i+1] != '0' && seg[i+1] != '1') {
					return nil, false
				}
				i++
			}
		}
		seg = strings.ReplaceAll(strings.ReplaceAll(seg, "~1", "/"), "~0", "~")
		switch v := node.(type) {
		case Object:
			var ok bool
			node, ok = v[seg]
			if !ok {
				return nil, false
			}
		case []any:
			i, err := strconv.Atoi(seg)
			if err != nil || i < 0 || i >= len(v) || strconv.Itoa(i) != seg {
				return nil, false
			}
			node = v[i]
		default:
			return nil, false
		}
	}
	return node, true
}

// Fragment decoding precedes pointer unescaping. External resources are
// never fetched by this resolver.
func localRef(root Object, ref string) (any, bool) {
	if !strings.HasPrefix(ref, "#") {
		return nil, false
	}
	decoded, err := url.PathUnescape(ref)
	if err != nil {
		return nil, false
	}
	return pointer(root, decoded)
}

var statusPattern = regexp.MustCompile("^(default|[1-5]([0-9]{2}|XX))$")
var pathVariable = regexp.MustCompile(`\{([^{}]+)\}`)

func Validate(data []byte) error {
	doc, err := Decode(data)
	if err != nil {
		return err
	}
	ver := str(doc["openapi"])
	if doc["swagger"] != "2.0" && !strings.HasPrefix(ver, "3.0.") && !strings.HasPrefix(ver, "3.1.") && !strings.HasPrefix(ver, "3.2.") {
		return fmt.Errorf("invalid specification version")
	}
	if str(object(doc["info"])["title"]) == "" || str(object(doc["info"])["version"]) == "" || object(doc["paths"]) == nil {
		return fmt.Errorf("missing info or paths")
	}
	var visit func(any) error
	visit = func(v any) error {
		switch x := v.(type) {
		case []any:
			for _, a := range x {
				if err := visit(a); err != nil {
					return err
				}
			}
		case Object:
			if ref, ok := x["$ref"]; ok {
				if _, found := localRef(doc, str(ref)); !found {
					return fmt.Errorf("unresolved or external reference %v", ref)
				}
			}
			seen := map[string]bool{}
			for _, item := range array(x["required"]) {
				s, ok := item.(string)
				if !ok || seen[s] {
					return fmt.Errorf("invalid or duplicate required %v", item)
				}
				seen[s] = true
			}
			for k, val := range x {
				switch k {
				case "example", "enum", "const":
					continue
				case "default":
					if x["description"] != nil {
						continue
					}
				case "properties", "patternProperties", "dependentSchemas", "$defs", "definitions", "schemas", "securitySchemes", "links", "callbacks", "pathItems", "headers", "requestBodies", "responses", "parameters", "examples":
					if dict := object(val); dict != nil {
						for _, entry := range dict {
							if err := visit(entry); err != nil {
								return err
							}
						}
						continue
					}
				}
				if err := visit(val); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := visit(doc); err != nil {
		return err
	}
	legacy := doc["swagger"] == "2.0"
	defs := object(object(doc["components"])["securitySchemes"])
	if legacy {
		defs = object(doc["securityDefinitions"])
	}
	for id, raw := range defs {
		def := object(raw)
		if id == "" || def["$ref"] == nil && !validScheme(def, legacy) {
			return fmt.Errorf("invalid security scheme %q", id)
		}
	}
	if err := validateSecurity(doc, defs, legacy); err != nil {
		return err
	}
	ids := map[string]bool{}
	templates := map[string]string{}
	for path, item := range object(doc["paths"]) {
		if !strings.HasPrefix(path, "/") || object(item) == nil {
			return fmt.Errorf("invalid path %q", path)
		}
		shape := pathVariable.ReplaceAllString(path, "{}")
		if prev := templates[shape]; prev != "" && prev != path {
			return fmt.Errorf("ambiguous paths %s and %s", prev, path)
		}
		templates[shape] = path
		for method, v := range object(item) {
			if !isMethod(strings.ToUpper(method)) {
				continue
			}
			op := object(v)
			if err := validateSecurity(op, defs, legacy); err != nil {
				return err
			}
			id := str(op["operationId"])
			if _, exists := op["operationId"]; exists && id == "" {
				return fmt.Errorf("operationId must be a non-empty string")
			}
			if id != "" && ids[id] {
				return fmt.Errorf("duplicate operationId %q", id)
			}
			ids[id] = true
			params := map[string]bool{}
			for _, entry := range append(array(object(item)["parameters"]), array(op["parameters"])...) {
				q := object(entry)
				if ref := str(q["$ref"]); ref != "" {
					resolved, _ := localRef(doc, ref)
					q = object(resolved)
				}
				name, in := str(q["name"]), str(q["in"])
				if in == "header" {
					name = strings.ToLower(name)
				}
				if name == "" || in == "" || params[in+" "+name] {
					return fmt.Errorf("invalid or duplicate parameter %s %s", name, in)
				}
				params[in+" "+name] = true
				if in == "path" && (q["required"] != true || !strings.Contains(path, "{"+name+"}")) {
					return fmt.Errorf("invalid path parameter %s", name)
				}
			}
			for _, m := range pathVariable.FindAllStringSubmatch(path, -1) {
				if !params["path "+m[1]] {
					return fmt.Errorf("missing path parameter %s", m[1])
				}
			}
			responses := object(op["responses"])
			if len(responses) == 0 {
				return fmt.Errorf("missing responses for %s %s", method, path)
			}
			if err := media(object(op["requestBody"])); err != nil {
				return err
			}
			for code, response := range responses {
				if !statusPattern.MatchString(code) {
					return fmt.Errorf("invalid response status %s", code)
				}
				resp := object(response)
				if resp["description"] == nil && resp["$ref"] == nil {
					return fmt.Errorf("missing response description %s", code)
				}
				if err := media(resp); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
func media(o Object) error {
	for name := range object(o["content"]) {
		if _, _, err := mime.ParseMediaType(name); err != nil {
			return err
		}
	}
	return nil
}
