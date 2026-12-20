// Package gospec derives OpenAPI contracts from typed Go source.
package gospec

import (
	"context"
	"encoding/json"
	"fmt"
	"go.yaml.in/yaml/v3"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Object = map[string]any
type Metrics struct{ Visits int }

func (b *Builder) Metrics(fn func(Metrics)) *Builder { b.metrics = fn; return b }

type Builder struct {
	wireTypes       map[string]Object
	wireError       error
	disabled        []Selector
	naming          NamingStrategy
	identities      []Identity
	evidence        func(Evidence)
	operations      []OperationRule
	metrics         func(Metrics)
	cache           *Cache
	input, output   policy
	validation      []string
	aliases         map[string]string
	rules           []Rule
	plugins         []Plugin
	strict          bool
	dialect, format string

	limits                          Limits
	adapters                        []Adapter
	dir, title, version, tags, path string
	patterns                        []string
	tests                           bool
	writer                          io.Writer
}

func New() *Builder {
	return &Builder{validation: []string{"binding", "validate"}, aliases: map[string]string{}, dir: ".", title: "API", version: "1.0.0", patterns: []string{"./..."}}
}
func (b *Builder) Dir(s string) *Builder         { b.dir = s; return b }
func (b *Builder) Title(s string) *Builder       { b.title = s; return b }
func (b *Builder) Version(s string) *Builder     { b.version = s; return b }
func (b *Builder) Output(s string) *Builder      { b.path = s; return b }
func (b *Builder) Writer(w io.Writer) *Builder   { b.writer = w; return b }
func (b *Builder) Packages(s ...string) *Builder { b.patterns = s; return b }
func (b *Builder) BuildTags(s string) *Builder   { b.tags = s; return b }
func (b *Builder) Tests(v bool) *Builder         { b.tests = v; return b }

// WireType assigns an explicit wire schema to a named type with a custom codec.
// The builder owns an isolated JSON copy. Invalid or ambiguous selectors fail Build.
func (b *Builder) WireType(symbol Selector, schema Object) *Builder {
	if symbol.Package == "" || symbol.Name == "" || symbol.Receiver != "" || schema == nil {
		b.wireError = fmt.Errorf("invalid wire type selector or schema")
		return b
	}
	key := symbol.Package + "." + symbol.Name
	if b.wireTypes == nil {
		b.wireTypes = map[string]Object{}
	}
	if b.wireTypes[key] != nil {
		b.wireError = fmt.Errorf("duplicate wire type %s", key)
		return b
	}
	data, err := json.Marshal(schema)
	if err != nil {
		b.wireError = err
		return b
	}
	def, err := Decode(data)
	if err != nil {
		b.wireError = err
		return b
	}
	b.wireTypes[key] = def
	return b
}
func (b *Builder) Generate(ctx context.Context) error {
	data, _, err := b.Build(ctx)
	if err != nil {
		return err
	}
	if b.writer != nil {
		n, err := b.writer.Write(data)
		if err == nil && n != len(data) {
			return io.ErrShortWrite
		}
		return err
	}
	if b.path == "" {
		return fmt.Errorf("specify Output or Writer, or use Build")
	}
	return WriteAtomic(ctx, b.path, data)
}

type renderer struct {
	chain []*types.Named
	*program
	deniedNull map[fieldScope]bool
	schemas    Object
	names      map[string]string
	operation  string
	current    payload
}

func (b *Builder) Build(ctx context.Context) ([]byte, []Diagnostic, error) {
	ctx, err := b.guard(ctx)
	if err != nil {
		return nil, nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	for _, pattern := range b.patterns {
		if strings.HasPrefix(pattern, "-") {
			return nil, nil, fmt.Errorf("invalid package pattern %q", pattern)
		}
	}
	key, cacheable := b.identity(ctx)
	if cacheable {
		if data := b.cache.get(key); data != nil {
			return data, nil, ctx.Err()
		}
	}
	p, err := analyze(ctx, b)
	if err != nil {
		return nil, nil, err
	}
	if b.metrics != nil {
		b.metrics(Metrics{p.visits})
	}
	d := renderer{program: p, schemas: Object{}}
	d.prepare()
	if len(p.routes) == 0 {
		p.issues = append(p.issues, diagnostic("EMPTY", "", "no HTTP operations found; check package selection and adapters", ""))
	}
	paths := Object{}
	indexed := indexPaths(p.routes)
	doc := Object{"openapi": "3.1.2", "info": Object{"title": b.title, "version": b.version}, "paths": paths, "components": Object{"schemas": d.schemas}}
	for _, r := range p.routes {
		d.operation = r.method + " " + r.path
		if b.evidence != nil {
			b.evidence(Evidence{d.operation, r.source, "route", "statically inferred"})
			if r.request != nil {
				b.evidence(Evidence{d.operation, r.request.source, "request", fmt.Sprint(r.request.typ)})
			}
			for _, v := range r.responses {
				b.evidence(Evidence{d.operation, v.source, v.code, v.media + " " + fmt.Sprint(v.typ)})
			}
			for _, alt := range r.auth {
				for _, cred := range alt {
					b.evidence(Evidence{d.operation, r.source, "security", cred.ID})
				}
			}
		}
		meta := indexed[r]
		var params []Object
		seen := map[string]bool{}
		for _, q := range r.params {
			k := q.in + " " + q.name
			if q.in == "header" {
				k = strings.ToLower(k)
			}
			if r.credential(q) {
				continue
			}
			if seen[k] {
				continue
			}
			seen[k] = true
			entry := d.parameter(q)
			if q.in == "path" {
				if meta.wildcards[q.name] {
					entry["x-gospec-wildcard"] = true
				}
				if pattern := meta.constraints[q.name]; pattern != "" {
					object(entry["schema"])["pattern"] = "^(?:" + pattern + ")$"
				}
			}
			params = append(params, entry)
		}
		path := meta.path
		if paths[path] == nil {
			paths[path] = Object{}
		}
		responses := Object{}
		op := Object{"operationId": meta.id, "responses": responses}
		if r.host != "" {
			op["servers"] = []Object{{"url": "//" + r.host}}
		}
		if len(params) > 0 {
			op["parameters"] = params
		}
		if r.doc != "" {
			s, desc, _ := strings.Cut(r.doc, "\n")
			op["summary"] = s
			if desc != "" {
				op["description"] = strings.TrimSpace(desc)
			}
		}
		if body := d.requestBodies(r); body != nil {
			op["requestBody"] = body
		}
		for _, v := range r.responses {
			out := object(responses[v.code])
			if out == nil {
				out = Object{"description": "HTTP " + v.code}
				responses[v.code] = out
			}
			if len(r.headers) > 0 {
				headers := Object{}
				for name := range r.headers {
					if name != "" {
						headers[name] = Object{"schema": Object{"type": "string"}}
					}
				}
				out["headers"] = headers
			}
			if v.typ != nil {
				entry := d.content(v, false)
				current := object(out["content"])
				if current == nil {
					out["content"] = entry
					continue
				}
				before := object(current[v.media])["schema"]
				after := object(entry[v.media])["schema"]
				if before == nil {
					current[v.media] = entry[v.media]
				} else {
					current[v.media] = Object{"schema": mergeVariants(object(before), object(after))}
				}
			}
		}
		if len(responses) == 0 {
			p.issues = append(p.issues, diagnostic("RESPONSES", r.source, d.operation+" has no resolved response", d.operation))
			responses["default"] = Object{"description": "Unresolved response"}
		}
		method := strings.ToLower(r.method)
		if object(paths[path])[method] != nil {
			return nil, p.issues, fmt.Errorf("duplicate route %s %s at %s", method, path, r.source)
		}
		if err := p.renderSecurity(r, op, object(doc["components"])); err != nil {
			return nil, p.issues, err
		}
		if len(r.auth) == 0 && (responses["401"] != nil || responses["403"] != nil) {
			p.issues = append(p.issues, diagnostic("SECURITY", r.source, d.operation+" rejects access but the security scheme is unknown", d.operation))
			op["x-gospec-security"] = "unresolved"
		}
		operation := Operation{r.method, path, r.source, op}
		for _, rule := range b.operations {
			if err := protectedCallback(func() error { return rule.Apply(ctx, &operation) }); err != nil {
				return nil, p.issues, fmt.Errorf("operation rule %s: %w", rule.Name, err)
			}
		}
		object(paths[path])[method] = operation.Definition
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, p.issues, err
	}
	doc, err = Decode(raw)
	if err != nil {
		return nil, p.issues, err
	}
	if err = convert(doc, b.dialect); err != nil {
		return nil, p.issues, err
	}
	for _, plugin := range b.plugins {
		if err = protectedCallback(func() error { return plugin.Apply(ctx, doc) }); err != nil {
			return nil, p.issues, fmt.Errorf("plugin %s: %w", plugin.Name, err)
		}
	}
	if err = ctx.Err(); err != nil {
		return nil, p.issues, err
	}
	if len(p.issues) > 0 && b.strict {
		return nil, p.issues, fmt.Errorf("strict: %s %s", p.issues[0].Code, p.issues[0].Message)
	}
	for _, issue := range p.issues {
		if issue.Severity == "error" {
			return nil, p.issues, fmt.Errorf("%s: %s", issue.Code, issue.Message)
		}
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, p.issues, err
	}
	if err = Validate(data); err != nil {
		return nil, p.issues, err
	}
	switch b.format {
	case "yaml", "yml":
		normalized, decodeErr := Decode(data)
		if decodeErr != nil {
			return nil, p.issues, decodeErr
		}
		data, err = yaml.Marshal(forYAML(normalized))
		if err == nil {
			err = Validate(data)
		}
	case "", "json":
		data = append(data, '\n')
	default:
		return nil, p.issues, fmt.Errorf("unknown format %q", b.format)
	}
	if cacheable && err == nil && len(p.issues) == 0 {
		if after, ok := b.identity(ctx); ok && after == key {
			b.cache.put(key, data)
		}
	}
	if ctx.Err() != nil {
		return nil, p.issues, ctx.Err()
	}
	return data, p.issues, err
}

// WriteAtomic replaces the destination only after closing a complete file.
func WriteAtomic(ctx context.Context, path string, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".gospec-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
