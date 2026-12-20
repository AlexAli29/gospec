package gospec

import (
	"go/ast"
	"go/types"
	"reflect"
	"slices"
	"strings"
)

func (f *frame) addParameters(call *ast.CallExpr, t types.Type, tag, in string) {
	if t == nil {
		return
	}
	t, _ = deref(t)
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		f.warn("PARAMETER", call, "unresolved parameter object")
		return
	}
	for i := 0; i < st.NumFields(); i++ {
		v := st.Field(i)
		if !v.Exported() {
			continue
		}
		raw := st.Tag(i)
		name, opts, _ := strings.Cut(reflect.StructTag(raw).Get(tag), ",")
		if name == "-" {
			continue
		}
		if name == "" {
			name = v.Name()
		}
		f.op.params = append(f.op.params, param{name: name, in: in, field: v, tag: raw, required: slices.Contains(strings.Split(opts, ","), "required")})
	}
}
func (d *renderer) parameter(q param) Object {
	result := Object{"name": q.name, "in": q.in, "required": q.required || q.in == "path", "schema": Object{"type": "string"}}
	if q.vector || q.deep {
		result["style"] = "form"
		result["explode"] = true
		result["schema"] = Object{"type": "array", "items": Object{"type": "string"}}
		if q.deep {
			result["style"] = "deepObject"
			result["schema"] = Object{"type": "object", "additionalProperties": Object{"type": "string"}}
		}
	}
	if q.field == nil {
		return result
	}
	d.current = payload{source: d.location(q.field.Pos())}
	t, _ := deref(q.field.Type())
	switch t.Underlying().(type) {
	case *types.Basic, *types.Array, *types.Slice:
	default:
		d.issues = append(d.issues, diagnostic("PARAMETER", d.current.source, "nested parameter requires an explicit serialization rule", d.operation))
		return result
	}
	schema := d.schema(t.Underlying(), true, true, "")
	field := Field{Symbol: q.field, Schema: schema, Source: d.current.source, Required: q.required, Tag: reflect.StructTag(q.tag), Input: true, Name: q.name, Operation: d.operation}
	for _, name := range d.config.validation {
		if raw := field.Tag.Get(name); raw != "" {
			d.constraints(&field, raw)
		}
	}
	result["required"] = field.Required
	result["schema"] = schema
	if schema["type"] == "array" {
		result["style"] = "form"
		result["explode"] = true
		if q.in == "header" {
			result["style"] = "simple"
			result["explode"] = false
		}
	}
	return result
}
