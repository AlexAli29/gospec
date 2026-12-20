package gospec

import (
	"go/ast"
	"go/types"
	"strings"
)

// Goa decouples the service type from its transport projections. Keep the
// transport fields and tags, taking the public name from the conversion.
func (p *program) goaModel(wire, service types.Type) {
	if wire == nil || service == nil {
		return
	}
	wire, _ = deref(wire)
	service, _ = deref(service)
	w, wok := wire.(*types.Named)
	s, sok := service.(*types.Named)
	if !wok || !sok || w.Obj().Pkg() == s.Obj().Pkg() {
		return
	}
	p.wireNames[w] = s.Obj().Name()
}
func (p *program) goaRoute(h function) {
	info := h.pkg.TypesInfo
	op := &route{}
	inspectCalls(h.decl.Body, info, func(c *ast.CallExpr, fn *types.Func) {
		if ident(fn) == (Selector{goaHTTP, "Muxer", "Handle"}) && len(c.Args) == 3 {
			op.method = literal(info, c.Args[0])
			op.path = literal(info, c.Args[1])
			op.source = p.pos(c)
		}
	})
	if op.source == "" {
		return
	}
	if !isMethod(op.method) || op.path == "" {
		p.warn("DYNAMIC_ROUTE", h.decl, "unresolved Goa mount")
		return
	}
	endpoint := strings.TrimSuffix(strings.TrimPrefix(h.decl.Name.Name, "Mount"), "Handler")
	for fn, f := range p.funcs {
		if f.pkg != h.pkg || !p.generated[fn] {
			continue
		}
		sig := fn.Signature()
		if sig.Results().Len() != 1 || sig.Params().Len() == 0 {
			continue
		}
		result := sig.Results().At(0).Type()
		param := sig.Params().At(0).Type()
		if strings.HasSuffix(receiver(result), "ResponseBody") {
			p.goaModel(result, param)
		}
		if receiver(param) == endpoint+"RequestBody" && strings.HasPrefix(fn.Name(), "New") {
			ast.Inspect(f.decl.Body, func(n ast.Node) bool {
				if v, ok := n.(*ast.CompositeLit); ok && v.Type != nil {
					raw := info.TypeOf(v.Type)
					if raw != nil && fieldsOf(raw) != nil {
						for _, elem := range v.Elts {
							ast.Inspect(elem, func(n ast.Node) bool {
								if sel, ok := n.(*ast.SelectorExpr); ok && types.Identical(info.TypeOf(sel.X), param) {
									p.goaModel(param, raw)
								}
								return true
							})
						}
					}
				}
				return true
			})
		}
	}
	if decoder, ok := p.generatedFunction(h.pkg.Types, "Decode"+endpoint+"Request"); ok {
		inspectCalls(decoder.decl.Body, info, func(c *ast.CallExpr, fn *types.Func) {
			if len(c.Args) != 1 {
				return
			}
			switch ident(fn) {
			case Selector{"net/url", "Values", "Get"}:
				op.params = append(op.params, param{in: "query", name: literal(info, c.Args[0])})
			case Selector{goaHTTP, "Decoder", "Decode"}:
				body := generatedBody(info.TypeOf(c.Args[0]), goaHTTP, p.pos(c))
				op.request = &body
			}
		})
	}
	for _, suffix := range []string{"Response", "Error"} {
		encoder, ok := p.generatedFunction(h.pkg.Types, "Encode"+endpoint+suffix)
		if !ok {
			continue
		}
		var body types.Type
		inspectCalls(encoder.decl.Body, info, func(c *ast.CallExpr, fn *types.Func) {
			if fn.Pkg() == h.pkg.Types && strings.HasSuffix(fn.Name(), "ResponseBody") && fn.Signature().Results().Len() == 1 {
				body = fn.Signature().Results().At(0).Type()
			}
			if ident(fn) == (Selector{"net/http", "ResponseWriter", "WriteHeader"}) && len(c.Args) == 1 {
				out := generatedBody(body, goaHTTP, p.pos(c))
				out.code = literal(info, c.Args[0])
				op.responses = append(op.responses, out)
				body = nil
			}
		})
	}
	p.routes = append(p.routes, op)
}
func (p *program) goaField(field *Field) {
	if !field.Input {
		return
	}
	name, _, _ := strings.Cut(field.Path, ".")
	h, ok := p.generatedFunction(field.Symbol.Pkg(), "Validate"+name)
	if !ok {
		return
	}
	info := h.pkg.TypesInfo
	inspectCalls(h.decl.Body, info, func(c *ast.CallExpr, fn *types.Func) {
		if ident(fn).Package != "goa.design/goa/v3/pkg" || len(c.Args) == 0 {
			return
		}
		attr := literal(info, c.Args[0])
		switch fn.Name() {
		case "MissingFieldError":
			if attr == field.Name {
				field.Required = true
				field.Nullable = false
			}
		case "InvalidLengthError":
			if attr == "body."+field.Name && len(c.Args) == 5 && literal(info, c.Args[4]) == "true" {
				p.applyLength(field, literal(info, c.Args[3]))
			}
		}
	})
}
