package gospec

import (
	"go/types"
	"reflect"
	"slices"
	"strings"
)

// xmlStructure handles direct encoding/xml elements, repeated elements and
// attributes. Complex paths require an explicit schema supplied by a plugin.
func (d *renderer) xmlStructure(st *types.Struct, input bool, owner string) Object {
	props := Object{}
	schema := Object{"type": "object", "properties": props}
	var keys []string
	for i := 0; i < st.NumFields(); i++ {
		v := st.Field(i)
		if !v.Exported() {
			continue
		}
		raw := reflect.StructTag(st.Tag(i)).Get("xml")
		if raw == "-" {
			continue
		}
		name, options, _ := strings.Cut(raw, ",")
		if v.Name() == "XMLName" {
			if name != "" {
				schema["xml"] = Object{"name": name}
			}
			continue
		}
		if name == "" {
			name = v.Name()
		}
		flags := strings.Split(options, ",")
		if strings.ContainsAny(name, "> ") || v.Embedded() || options != "" && !slices.Contains(flags, "attr") && !slices.Contains(flags, "omitempty") {
			d.issues = append(d.issues, diagnostic("XML_MAPPING", d.location(v.Pos()), owner+"."+v.Name()+" needs an explicit XML mapping", d.operation))
		}
		if _, exists := props[name]; exists {
			d.issues = append(d.issues, diagnostic("DUPLICATE_FIELD", d.location(v.Pos()), name, d.operation))
			continue
		}
		t, ptr := deref(v.Type())
		def := d.schema(t, input, true, owner)
		if slices.Contains(flags, "attr") {
			def["xml"] = Object{"attribute": true, "name": name}
		}
		_, list := t.Underlying().(*types.Slice)
		if !input && !ptr && !list && !slices.Contains(flags, "omitempty") {
			keys = append(keys, name)
		}
		props[name] = def
	}
	slices.Sort(keys)
	if len(keys) > 0 {
		schema["required"] = keys
	}
	return schema
}
