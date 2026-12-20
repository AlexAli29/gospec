package gospec

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

func sanitize(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
			b.WriteRune(r)
		} else {
			fmt.Fprintf(&b, "_%x", r)
		}
	}
	if b.Len() == 0 {
		return "Value"
	}
	if unicode.IsDigit(rune(b.String()[0])) {
		return "T" + b.String()
	}
	return b.String()
}
func suffix(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s)))[:10] }
func short(t types.Type) string {
	switch x := types.Unalias(t).(type) {
	case *types.Named:
		name := x.Obj().Name()
		for a := range x.TypeArgs().Types() {
			name += short(a)
		}
		return sanitize(name)
	case *types.Pointer:
		return "Ptr" + short(x.Elem())
	case *types.Slice:
		return "List" + short(x.Elem())
	case *types.Basic:
		return x.Name()
	}
	return "Value" + suffix(t.String())
}

func (d *renderer) prepare() {
	b := d.config
	identities, _ := b.identityRules()
	live := map[string]string{}
	reserved := map[string]string{}
	for _, id := range identities {
		reserved[strings.ToLower(sanitize(id.Name))] = id.ID
	}
	uses := map[string]int{}
	bases := map[string]string{}
	// The same service can have multiple generated projections. Only combine
	// equal wire structs whose conversions name the same service type.
	projections := map[string]string{}
	representative := map[string]string{}
	var walk func(types.Type, int)
	walk = func(t types.Type, dir int) {
		if t == nil {
			return
		}
		switch x := types.Unalias(t).(type) {
		case *types.Named:
			k := d.typeKey(x)
			if uses[k]&dir != 0 {
				return
			}
			uses[k] |= dir
			base := short(x)
			if wire := d.wireNames[x]; wire != "" {
				base = wire
				identity := x.Obj().Pkg().Path() + "." + wire + "=" + types.TypeString(x.Underlying(), nil)
				if first, ok := projections[identity]; ok {
					representative[k] = first
				} else {
					projections[identity] = k
				}
			}
			if alias := b.aliases[k]; alias != "" {
				base = sanitize(alias)
			}
			if id := identities[k]; id.ID != "" {
				if previous := live[id.ID]; previous != "" && previous != k {
					d.issues = append(d.issues, diagnostic("IDENTITY", d.location(x.Obj().Pos()), "multiple active declarations for "+id.ID, ""))
				}
				live[id.ID] = k
				base = sanitize(id.Name)
			} else if reserved[strings.ToLower(base)] != "" || b.naming == QualifiedNames && b.aliases[k] == "" {
				base += "_" + suffix(k)
			}
			bases[k] = base
			walk(x.Underlying(), dir)
		case *types.Struct:
			for _, c := range fields(x) {
				walk(c.v.Type(), dir)
			}
		case *types.Pointer:
			walk(x.Elem(), dir)
		case *types.Slice:
			walk(x.Elem(), dir)
		case *types.Array:
			walk(x.Elem(), dir)
		case *types.Map:
			walk(x.Elem(), dir)
		}
	}
	for _, r := range d.routes {
		if r.request != nil {
			walk(r.request.typ, 1)
			for _, body := range r.otherBodies {
				walk(body.typ, 1)
			}
		}
		for _, v := range r.responses {
			walk(v.typ, 2)
		}
	}
	d.names = map[string]string{}
	counts := map[string]int{}
	for k, base := range bases {
		for _, input := range []bool{false, true} {
			dir := 2
			post := "Output"
			if input {
				dir = 1
				post = "Input"
			}
			if uses[k]&dir == 0 {
				continue
			}
			name := base
			if uses[k] == 3 {
				name += post
			}
			d.names[fmt.Sprint(input, k)] = name
			if representative[k] == "" {
				counts[strings.ToLower(name)]++
			}
		}
	}
	for k, n := range d.names {
		if counts[strings.ToLower(n)] > 1 {
			d.names[k] = n + "_" + suffix(k)
		}
	}
}
func nullable(s Object) Object { return Object{"anyOf": []Object{s, {"type": "null"}}} }
func (d *renderer) content(v payload, input bool) Object {
	d.current = v
	t := v.typ
	if input && t != nil {
		t, _ = deref(t)
	}
	if t == nil {
		return nil
	}
	if isStream(v.media) {
		return Object{v.media: Object{"schema": Object{"type": "string"}, "x-gospec-stream": true}}
	}
	if opaque(v.media) {
		return Object{v.media: Object{"schema": Object{"type": "string", "format": "binary"}}}
	}
	schema := d.schema(t, input, false, "")
	if !input && v.literal != nil && v.media != "application/xml" {
		d.checkLiteral(t, v)
	}
	return Object{v.media: Object{"schema": schema}}
}

type fieldScope struct {
	symbol                 *types.Var
	operation, code, media string
}

func (d *renderer) scope(symbol *types.Var) fieldScope {
	return fieldScope{symbol, d.operation, d.current.code, d.current.media}
}

func (d *renderer) checkLiteral(t types.Type, v payload) {
	t, _ = deref(t)
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return
	}
	p := d.config.output
	for _, c := range fields(st) {
		if c.depth != 0 || c.empty || c.zero {
			continue
		}
		if val, present := v.literal[c.v.Name()]; present && val.text != "nil" {
			continue
		}
		if canNull(c.v.Type(), policy{}) && (!canNull(c.v.Type(), p) || d.deniedNull[d.scope(c.v)]) {
			d.issues = append(d.issues, diagnostic("WIRE_NULL", v.source, fmt.Sprintf("%s %s.%s emits %q:null; initialize a non-nil value or allow null", d.operation, short(t), c.name, c.name), d.operation))
		}
	}
}

// Omission is tested on the outer value. A non-nil pointer can still
// reference another nil pointer or a nil slice, map or interface.
func fieldNull(t types.Type, p policy, input, omit bool) bool {
	if input || !omit {
		return canNull(t, p)
	}
	if outer, ok := t.Underlying().(*types.Pointer); ok {
		return canNull(outer.Elem(), p)
	}
	return false
}
func canNull(t types.Type, p policy) bool {
	switch t.Underlying().(type) {
	case *types.Pointer:
		return enabled(p.pointers, true)
	case *types.Map:
		return enabled(p.maps, true)
	case *types.Slice:
		return enabled(p.slices, true)
	case *types.Interface:
		return true
	}
	return false
}
func (d *renderer) schema(t types.Type, input, nonNull bool, owner string) Object {
	policy := d.config.output
	if input {
		policy = d.config.input
	}
	if d.current.media != "application/xml" && !nonNull && canNull(t, policy) {
		return nullable(d.schema(t, input, true, owner))
	}
	switch x := types.Unalias(t).(type) {
	case *types.Pointer:
		return d.schema(x.Elem(), input, true, owner)
	case *types.Named:
		k := d.typeKey(x)
		if wire := d.config.wireTypes[k]; wire != nil {
			buf, err := json.Marshal(wire)
			if err != nil {
				d.issues = append(d.issues, diagnostic("PLUGIN", d.current.source, err.Error(), d.operation))
				return Object{}
			}
			schema, err := Decode(buf)
			if err != nil {
				d.issues = append(d.issues, diagnostic("PLUGIN", d.current.source, err.Error(), d.operation))
				return Object{}
			}
			return schema
		}
		switch k {
		case "net/netip.Addr", "net/netip.AddrPort", "net/netip.Prefix":
			return Object{"type": "string"}
		case "github.com/jackc/pgx/v5/pgtype.Text":
			return nullable(Object{"type": "string"})
		case "github.com/jackc/pgx/v5/pgtype.Int2", "github.com/jackc/pgx/v5/pgtype.Int4", "github.com/jackc/pgx/v5/pgtype.Int8":
			return nullable(Object{"type": "integer"})
		case "github.com/jackc/pgx/v5/pgtype.Bool":
			return nullable(Object{"type": "boolean"})
		case "github.com/jackc/pgx/v5/pgtype.UUID":
			return nullable(Object{"type": "string", "format": "uuid"})
		case "github.com/shopspring/decimal.NullDecimal":
			return nullable(Object{"type": "string"})
		case "google.golang.org/protobuf/types/known/wrapperspb.StringValue":
			if d.current.codec == "google.golang.org/protobuf/encoding/protojson" {
				return Object{"type": "string"}
			}
		case "time.Time":
			return Object{"type": "string", "format": "date-time"}
		case "encoding/json.Number":
			return Object{"type": "number"}
		case "encoding/json.RawMessage", "encoding/json/jsontext.Value":
			return Object{}
		case "github.com/google/uuid.UUID", "github.com/gofrs/uuid/v5.UUID":
			return Object{"type": "string", "format": "uuid"}
		case "github.com/shopspring/decimal.Decimal":
			return Object{"type": "string"}
		}
		name := d.names[fmt.Sprint(input, k)]
		if d.current.media == "application/xml" {
			if name == "" {
				name = short(x)
			}
			name += "XML"
		}
		if len(d.config.rules) > 0 || d.config.evidence != nil {
			name += "_" + suffix(d.operation+d.current.code+d.current.media)
		}
		if d.schemas[name] == nil {
			if method := customCodec(x, input); d.current.codec != ogenModule && method != "" && d.current.codec != "github.com/mailru/easyjson" {
				d.issues = append(d.issues, diagnostic("CUSTOM_CODEC", d.current.source, d.operation+" uses "+name+"."+method+"; supply an explicit wire schema", d.operation))
			}

			d.schemas[name] = Object{}
			d.chain = append(d.chain, x)
			d.schemas[name] = d.schema(x.Underlying(), input, true, x.Obj().Name())
			d.chain = d.chain[:len(d.chain)-1]
		}
		return Object{"$ref": "#/components/schemas/" + name}
	case *types.Struct:
		if d.current.media == "application/xml" {
			return d.xmlStructure(x, input, owner)
		}
		return d.structure(x, input, owner, policy)
	case *types.Slice:
		if b, ok := x.Elem().Underlying().(*types.Basic); ok && b.Kind() == types.Uint8 {
			return Object{"type": "string", "contentEncoding": "base64"}
		}
		return Object{"type": "array", "items": d.schema(x.Elem(), input, d.current.codec == swaggerRuntime || d.current.codec == goaHTTP, owner)}
	case *types.Array:
		return Object{"type": "array", "minItems": x.Len(), "maxItems": x.Len(), "items": d.schema(x.Elem(), input, false, owner)}
	case *types.Map:
		return d.mapSchema(x, input, owner)
	case *types.Basic:
		switch {
		case x.Info()&types.IsBoolean != 0:
			return Object{"type": "boolean"}
		case x.Info()&types.IsString != 0:
			return Object{"type": "string"}
		case x.Info()&types.IsInteger != 0:
			s := Object{"type": "integer"}
			if x.Info()&types.IsUnsigned != 0 {
				s["minimum"] = 0
			}
			if x.Kind() == types.Int64 {
				s["format"] = "int64"
			}
			return s
		case x.Info()&types.IsFloat != 0:
			return Object{"type": "number"}
		}
	case *types.Interface:
		return Object{}
	}
	d.issues = append(d.issues, diagnostic("TYPE", d.current.source, "unsupported JSON type "+t.String(), d.operation))
	return Object{}
}
func (d *renderer) structure(x *types.Struct, input bool, owner string, p policy) Object {
	props := Object{}
	s := Object{"type": "object", "properties": props}
	var keys []string
	for _, c := range fields(x) {
		t := c.v.Type()
		omit := c.empty && enabled(p.empty, true) || c.zero && enabled(p.zero, true)
		if !c.zero {
			switch a := t.Underlying().(type) {
			case *types.Struct:
				omit = false
			case *types.Array:
				omit = omit && a.Len() == 0
			}
		}
		required := enabled(p.required, !input) && !omit && !c.optional
		if d.current.codec == ogenModule {
			if st := fieldsOf(t); st != nil && st.NumFields() >= 2 && st.Field(0).Name() == "Value" && st.Field(1).Name() == "Set" {
				if obj, _, _ := types.LookupFieldOrMethod(t, true, nil, "IsSet"); obj != nil {
					t = st.Field(0).Type()
				}
			}
		}
		child := d.schema(t, input, true, owner)
		if c.formatted && d.current.codec != "github.com/mailru/easyjson" {
			d.issues = append(d.issues, diagnostic("JSON_FORMAT", d.location(c.v.Pos()), owner+"."+c.name+" uses an unmodeled format tag; verify codec acceptance", d.operation))
		}
		if c.quoted {
			// encoding/json applies the string option to scalar kinds after
			// dereferencing at most one unnamed pointer.
			inner, _ := deref(t)
			if basic, ok := inner.Underlying().(*types.Basic); ok && basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) != 0 {
				child = Object{"type": "string"}
			}
		}
		field := Field{Operation: d.operation, Status: d.current.code, Media: d.current.media, Source: d.location(c.v.Pos()), Description: d.docs[c.v.Pos()], Input: input, Symbol: c.v, Tag: c.tag, Name: c.name, Path: owner + "." + c.name, Schema: child, Required: required, Nullable: fieldNull(t, p, input, omit), Reason: "encoding/json"}
		if pkg := c.v.Pkg(); pkg != nil {
			field.Package = pkg.Path()
		}
		if input {
			for _, tag := range d.config.validation {
				if raw := c.tag.Get(tag); raw != "" {
					d.constraints(&field, raw)
					field.Reason += " > " + tag + "=" + raw
				}
			}
		}
		if d.current.codec == ogenModule {
			d.ogenField(&field)
		} else if d.current.codec == swaggerRuntime {
			d.swaggerField(&field)
		} else if d.current.codec == goaHTTP {
			d.goaField(&field)
		}

		if input && d.current.nonempty[c.v.Pos()] {
			field.Required = true
			field.Nullable = false
			d.constraints(&field, "required")
			field.Reason += " > empty input rejected"
		}
		if c.empty {
			field.Reason += " > omitempty"
		}
		if c.zero {
			field.Reason += " > omitzero"
		}
		if c.optional {
			field.Reason += " > embedded pointer"
		}
		field.Reason += fmt.Sprintf(" (required=%t nullable=%t)", field.Required, field.Nullable)
		d.apply(&field, owner)
		if !input && field.Original.Nullable && !field.Nullable {
			if d.deniedNull == nil {
				d.deniedNull = map[fieldScope]bool{}
			}
			d.deniedNull[d.scope(c.v)] = true
		}
		child = field.Schema
		if field.Nullable {
			child = nullable(child)
		}
		if field.Description != "" {
			child["description"] = field.Description
		}
		if _, exists := props[field.Name]; exists {
			d.issues = append(d.issues, diagnostic("DUPLICATE_FIELD", field.Source, field.Path, d.operation))
			continue
		}
		props[field.Name] = child
		if field.Required {
			keys = append(keys, field.Name)
		}
	}
	slices.Sort(keys)
	if len(keys) > 0 {
		s["required"] = keys
	}
	return s
}
func (d *renderer) constraints(field *Field, raw string) {
	s := field.Schema
	nested := false
	var valueSchema, container Object
	skipZero := false
	for _, token := range strings.Split(raw, ",") {
		k, arg, _ := strings.Cut(token, "=")
		switch k {
		case "required":
			if _, pointer := deref(field.Symbol.Type()); pointer && !nested {
				field.Required = true
				field.Nullable = false
				continue
			}
			if s["type"] == "string" {
				s["minLength"] = 1
			}
			if s["type"] == "integer" || s["type"] == "number" {
				s["not"] = Object{"const": 0}
			}
			if s["type"] == "boolean" {
				s["const"] = true
			}
			if !nested {
				field.Required = true
				field.Nullable = false
			}
		case "dive":
			nested = true
			skipZero = false
			container = s
			if item := object(s["items"]); item != nil {
				s = item
			} else if item := object(s["additionalProperties"]); item != nil {
				s = item
			} else {
				d.issues = append(d.issues, diagnostic("VALIDATION", field.Source, "dive needs an array or map", d.operation))
				return
			}
		case "keys":
			if valueSchema != nil || container == nil || container["additionalProperties"] == nil {
				d.issues = append(d.issues, diagnostic("VALIDATION", field.Source, "keys must follow a map dive", d.operation))
				return
			}
			valueSchema = s
			s = object(container["propertyNames"])
			if s == nil {
				s = Object{"type": "string"}
				container["propertyNames"] = s
			}
		case "endkeys":
			if valueSchema == nil {
				d.issues = append(d.issues, diagnostic("VALIDATION", field.Source, "endkeys without keys", d.operation))
				return
			}
			s = valueSchema
			valueSchema = nil
			skipZero = false
		case "omitempty":
			skipZero = true
		case "omitnil":
		case "oneof":
			values, ok := choices(arg, s["type"])
			if ok {
				if skipZero && s["type"] == "string" && !slices.Contains(values, any("")) {
					values = append(values, "")
				}
				s["enum"] = values
			} else {
				d.issues = append(d.issues, diagnostic("VALIDATION", field.Source, token, d.operation))
			}
		case "email", "uuid", "uri":
			s["format"] = k
		case "min", "max", "gte", "lte", "gt", "lt", "len":
			n, err := strconv.Atoi(arg)
			if err != nil {
				d.issues = append(d.issues, diagnostic("VALIDATION", field.Source, token, d.operation))
				continue
			}
			low, high := "minimum", "maximum"
			switch s["type"] {
			case "string":
				low, high = "minLength", "maxLength"
			case "array":
				low, high = "minItems", "maxItems"
			case "object":
				low, high = "minProperties", "maxProperties"
			}
			switch k {
			case "len":
				s[low] = n
				s[high] = n
			case "gt":
				if low == "minimum" {
					s["exclusiveMinimum"] = n
				} else {
					s[low] = n + 1
				}
			case "lt":
				if high == "maximum" {
					s["exclusiveMaximum"] = n
				} else {
					s[high] = n - 1
				}
			case "min", "gte":
				s[low] = n
			default:
				s[high] = n
			}
		default:
			d.issues = append(d.issues, diagnostic("VALIDATION", field.Source, "unmapped validation "+k, d.operation))
		}
	}
	if valueSchema != nil {
		d.issues = append(d.issues, diagnostic("VALIDATION", field.Source, "keys needs a matching endkeys", d.operation))
	}
}

// Check the actual encoding interfaces, including methods on a pointer.
func customCodec(n *types.Named, input bool) string {
	methods := []string{"MarshalJSON", "MarshalText"}
	if input {
		methods = []string{"UnmarshalJSON", "UnmarshalText"}
	}
	errType := types.Universe.Lookup("error").Type()
	dataType := types.NewSlice(types.Typ[types.Byte])
	for _, name := range methods {
		obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(n), false, nil, name)
		method, ok := obj.(*types.Func)
		if !ok {
			continue
		}
		sig := method.Signature()
		in, out := sig.Params(), sig.Results()
		if input {
			if !sig.Variadic() && in.Len() == 1 && out.Len() == 1 && types.Identical(in.At(0).Type(), dataType) && types.Identical(out.At(0).Type(), errType) {
				return name
			}
		} else if in.Len() == 0 && out.Len() == 2 && types.Identical(out.At(0).Type(), dataType) && types.Identical(out.At(1).Type(), errType) {
			return name
		}
	}
	return ""
}
