package gospec

import (
	"context"
	"fmt"
	"go/types"
	"reflect"
	"slices"
	"strings"
)

type policy struct{ required, pointers, slices, maps, empty, zero *bool }
type Option func(*policy)

func RequiredByDefault(v bool) Option { return func(p *policy) { p.required = &v } }
func NullablePointers(v bool) Option  { return func(p *policy) { p.pointers = &v } }
func NullableSlices(v bool) Option    { return func(p *policy) { p.slices = &v } }
func NullableMaps(v bool) Option      { return func(p *policy) { p.maps = &v } }
func RespectOmitEmpty(v bool) Option  { return func(p *policy) { p.empty = &v } }
func RespectOmitZero(v bool) Option   { return func(p *policy) { p.zero = &v } }
func (b *Builder) Requests(opts ...Option) *Builder {
	for _, o := range opts {
		o(&b.input)
	}
	return b
}
func (b *Builder) Responses(opts ...Option) *Builder {
	for _, o := range opts {
		o(&b.output)
	}
	return b
}
func (b *Builder) ValidationTags(tags ...string) *Builder { b.validation = tags; return b }
func (b *Builder) Strict(v bool) *Builder                 { b.strict = v; return b }
func (b *Builder) Alias(pkg, name, alias string) *Builder { b.aliases[pkg+"."+name] = alias; return b }
func (b *Builder) Dialect(v string) *Builder              { b.dialect = v; return b }
func (b *Builder) Format(v string) *Builder               { b.format = v; return b }
func enabled(v *bool, def bool) bool {
	if v == nil {
		return def
	}
	return *v
}

// TypeOf returns the package-qualified selector for a named Go type.
func TypeOf[T any]() Selector {
	t := reflect.TypeFor[T]()
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return Selector{Package: t.PkgPath(), Name: t.Name()}
}

// Method checks the signature without depending on runtime function addresses.
func Method[T, F any](name string, expr F) Selector {
	t := reflect.TypeFor[T]()
	m, ok := t.MethodByName(name)
	if !ok || m.Type != reflect.TypeOf(expr) {
		return Selector{}
	}
	s := TypeOf[T]()
	return Selector{Package: s.Package, Receiver: s.Name, Name: name}
}

// Decision records presence and nullability before application overrides.
type Decision struct {
	Required, Nullable bool
	Reason             string
}
type Field struct {
	Chain                                                                []*types.Named
	Original                                                             Decision
	Operation, Status, Media, Package, Source, Description, Path, Reason string
	Input                                                                bool
	Symbol                                                               *types.Var
	Tag                                                                  reflect.StructTag
	Name                                                                 string
	Schema                                                               Object
	Required, Nullable                                                   bool
}
type Rule struct {
	Name, Package, Type, Operation, Field string
	Apply                                 func(context.Context, *Field) error
}
type Plugin struct {
	Name  string
	Apply func(context.Context, Object) error
}

func (b *Builder) Rules(r ...Rule) *Builder     { b.rules = append(b.rules, r...); return b }
func (b *Builder) Plugins(p ...Plugin) *Builder { b.plugins = append(b.plugins, p...); return b }
func (r Rule) priority() int {
	switch {
	case r.Field != "":
		return 4
	case r.Operation != "":
		return 3
	case r.Type != "":
		return 2
	case r.Package != "":
		return 1
	}
	return 0
}

// Protect the caller from a panic in an extension without exposing its payload.
func protectedCallback(action func() error) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("callback panicked (%T)", v)
		}
	}()
	return action()
}

func (d *renderer) apply(field *Field, owner string) {
	field.Original = Decision{field.Required, field.Nullable, field.Reason}
	field.Chain = slices.Clone(d.chain)
	for level := 0; level <= 4; level++ {
		for _, r := range d.config.rules {
			if r.priority() != level || r.Package != "" && r.Package != field.Package || r.Type != "" && r.Type != owner || r.Operation != "" && r.Operation != field.Operation || r.Field != "" && r.Field != field.Symbol.Name() {
				continue
			}
			before := *field
			if err := protectedCallback(func() error { return r.Apply(d.ctx, field) }); err != nil {
				*field = before
				d.issues = append(d.issues, diagnostic("PLUGIN", field.Source, fmt.Sprintf("%s: %v", r.Name, err), d.operation))
				return
			}
			if field.Symbol == nil || field.Schema == nil || field.Name == "" {
				*field = before
				d.issues = append(d.issues, diagnostic("PLUGIN", field.Source, "invalid field returned by "+r.Name, d.operation))
				return
			}
			field.Reason += fmt.Sprintf(" > %s(required=%t nullable=%t)", r.Name, field.Required, field.Nullable)
		}
	}
	if d.config.evidence != nil {
		d.config.evidence(Evidence{field.Operation, field.Source, field.Path, fmt.Sprintf("%s → %s required=%t nullable=%t", field.Reason, field.Name, field.Required, field.Nullable)})
	}
}

type callbackKey struct{}

func (b *Builder) guard(ctx context.Context) (context.Context, error) {
	if b.wireError != nil {
		return nil, b.wireError
	}
	if ctx.Value(callbackKey{}) != nil {
		return nil, fmt.Errorf("recursive generation from callback")
	}
	if _, err := b.identityRules(); err != nil {
		return nil, err
	}
	for _, r := range b.rules {
		if strings.TrimSpace(r.Name) == "" || r.Apply == nil {
			return nil, fmt.Errorf("invalid field rule")
		}
	}
	for _, o := range b.operations {
		if strings.TrimSpace(o.Name) == "" || o.Apply == nil {
			return nil, fmt.Errorf("invalid operation rule")
		}
	}
	for _, p := range b.plugins {
		if strings.TrimSpace(p.Name) == "" || p.Apply == nil {
			return nil, fmt.Errorf("invalid plugin")
		}
	}
	return context.WithValue(ctx, callbackKey{}, true), nil
}
