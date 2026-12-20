package gospec

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

type Evidence struct{ Operation, Source, Subject, Decision string }

func (b *Builder) Explain(ctx context.Context, match string) ([]Evidence, error) {
	var log []Evidence
	copy := *b
	copy.evidence = func(e Evidence) { log = append(log, e) }
	if _, _, err := copy.Build(ctx); err != nil {
		return log, err
	}
	return slices.DeleteFunc(log, func(e Evidence) bool { return !strings.Contains(fmt.Sprint(e), match) }), nil
}

type Change struct{ Kind, Path, Detail string }

func Diff(before, after []byte) ([]Change, error) {
	var changes []Change
	docs := [2]Object{}
	for i, data := range [][]byte{before, after} {
		if err := Validate(data); err != nil {
			return nil, err
		}
		docs[i], _ = Decode(data)
	}
	for path, item := range object(docs[0]["paths"]) {
		for method, entry := range object(item) {
			if !isMethod(strings.ToUpper(method)) {
				continue
			}
			id := method + " " + path
			old := object(entry)
			next := object(object(object(docs[1]["paths"])[path])[method])
			if next == nil {
				changes = append(changes, Change{"request", id, "operation removed"})
				continue
			}
			if old["operationId"] != next["operationId"] {
				changes = append(changes, Change{"sdk", id, "operationId changed"})
			}
			for field, kind := range map[string]string{"requestBody": "request", "parameters": "request", "security": "request", "responses": "response"} {
				if !reflect.DeepEqual(old[field], next[field]) {
					detail := field + " changed"
					if field == "responses" {
						var delta []string
						for code := range object(next[field]) {
							if object(old[field])[code] == nil {
								delta = append(delta, code+" added")
							}
						}
						for code := range object(old[field]) {
							if object(next[field])[code] == nil {
								delta = append(delta, code+" removed")
							}
						}
						slices.Sort(delta)
						if len(delta) > 0 {
							detail += " (" + strings.Join(delta, ", ") + ")"
						}
					}
					changes = append(changes, Change{kind, id, detail})
				}
			}
		}
	}
	schemas := func(d Object) Object {
		if d["swagger"] != nil {
			return object(d["definitions"])
		}
		return object(object(d["components"])["schemas"])
	}
	uses := schemaUses(docs[0])
	prefix := "#/components/schemas/"
	if docs[0]["swagger"] != nil {
		prefix = "#/definitions/"
	}
	for name, old := range schemas(docs[0]) {
		next := schemas(docs[1])[name]
		if next == nil {
			changes = append(changes, Change{"sdk", name, "schema removed or renamed"})
			continue
		}
		if !reflect.DeepEqual(old, next) {
			escaped := strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
			dirs := uses[prefix+escaped]
			if len(dirs) == 0 {
				changes = append(changes, Change{"schema", name, "unreferenced schema changed"})
			}
			for kind := range dirs {
				changes = append(changes, Change{kind, name, schemaDetails(object(old), object(next), kind)})
			}
		}
	}
	slices.SortFunc(changes, func(a, b Change) int { return strings.Compare(fmt.Sprint(a), fmt.Sprint(b)) })
	return changes, nil
}

// Trace references from each direction independently. Marking a reference
// before descent keeps recursive DTOs and mutual references finite.
func schemaUses(doc Object) map[string]map[string]bool {
	uses := map[string]map[string]bool{}
	var walk func(any, string)
	walk = func(v any, kind string) {
		switch x := v.(type) {
		case []any:
			for _, a := range x {
				walk(a, kind)
			}
		case Object:
			if ref := str(x["$ref"]); ref != "" {
				if uses[ref] == nil {
					uses[ref] = map[string]bool{}
				}
				if !uses[ref][kind] {
					uses[ref][kind] = true
					target, _ := localRef(doc, ref)
					walk(target, kind)
				}
			}
			for k, child := range x {
				if k != "example" && k != "examples" && k != "default" {
					walk(child, kind)
				}
			}
		}
	}
	for _, item := range object(doc["paths"]) {
		walk(object(item)["parameters"], "request")
		for method, raw := range object(item) {
			if !isMethod(strings.ToUpper(method)) {
				continue
			}
			op := object(raw)
			walk(op["parameters"], "request")
			walk(op["requestBody"], "request")
			walk(op["responses"], "response")
		}
	}
	return uses
}

func allowsNull(s Object) bool {
	if s["nullable"] == true || s["type"] == "null" {
		return true
	}
	for _, v := range array(s["type"]) {
		if v == "null" {
			return true
		}
	}
	for _, key := range []string{"anyOf", "oneOf"} {
		for _, v := range array(s[key]) {
			if allowsNull(object(v)) {
				return true
			}
		}
	}
	return false
}

func schemaDetails(before, after Object, kind string) string {
	var facts []string
	note := func(subject, action string, breaking bool) {
		impact := "compatible"
		if breaking {
			impact = "breaking"
		}
		facts = append(facts, fmt.Sprintf("%s %s (%s)", subject, action, impact))
	}
	in := kind == "request"
	var compare func(string, Object, Object)
	compare = func(path string, a, b Object) {
		if reflect.DeepEqual(a, b) {
			return
		}
		if left, right := allowsNull(a), allowsNull(b); left != right {
			note(path, fmt.Sprintf("nullable %t to %t", left, right), left == in)
		}
		if !reflect.DeepEqual(a["enum"], b["enum"]) {
			removed, added := len(array(a["enum"])) == 0, len(array(b["enum"])) == 0
			if !removed && !added {
				for _, val := range array(a["enum"]) {
					if !slices.ContainsFunc(array(b["enum"]), func(x any) bool { return reflect.DeepEqual(x, val) }) {
						removed = true
					}
				}
				for _, val := range array(b["enum"]) {
					if !slices.ContainsFunc(array(a["enum"]), func(x any) bool { return reflect.DeepEqual(x, val) }) {
						added = true
					}
				}
			}
			note(path, "enum changed", in && removed || !in && added)
		}
		for _, v := range array(a["required"]) {
			if !slices.Contains(array(b["required"]), v) {
				note(path+"."+str(v), "no longer required", !in)
			}
		}
		for _, v := range array(b["required"]) {
			if !slices.Contains(array(a["required"]), v) {
				note(path+"."+str(v), "now required", in)
			}
		}
		properties := object(a["properties"])
		next := object(b["properties"])
		for key, v := range properties {
			if child, ok := next[key]; ok {
				compare(path+"."+key, object(v), object(child))
			} else {
				facts = append(facts, path+"."+key+" removed (review SDK and wire compatibility)")
			}
		}
		for key := range next {
			if _, ok := properties[key]; !ok && !slices.Contains(array(b["required"]), any(key)) {
				if a["additionalProperties"] == false && !in {
					note(path+"."+key, "optional property added to closed response", true)
				} else {
					note(path+"."+key, "optional property added", false)
				}
			}
		}
		for k := range a {
			switch k {
			case "enum", "required", "properties", "nullable", "description", "title", "examples":
				continue
			}
			if !reflect.DeepEqual(a[k], b[k]) {
				facts = append(facts, path+"."+k+" changed (review)")
			}
		}
		for k := range b {
			switch k {
			case "enum", "required", "properties", "nullable", "description", "title", "examples":
				continue
			}
			if _, ok := a[k]; !ok {
				facts = append(facts, path+"."+k+" added (review)")
			}
		}
	}
	compare("$", before, after)
	slices.Sort(facts)
	if len(facts) == 0 {
		return "schema metadata changed (review SDK)"
	}
	return strings.Join(facts, ", ")
}
