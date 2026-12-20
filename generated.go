package gospec

import (
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

const (
	swaggerRuntime = "github.com/go-openapi/runtime"
	goaHTTP        = "goa.design/goa/v3/http"
	gatewayRuntime = "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

// Generated registrations must be reached from the application. A generated
// package can contain both server and client code, as well as unused services.
func (p *program) generatedCall(fn *types.Func) bool {
	h, ok := p.funcs[fn]
	if !ok || !p.generated[fn] {
		return false
	}
	name := fn.Name()
	switch {
	case h.pkg.Imports[swaggerRuntime] != nil && name == "Serve" && fn.Signature().Recv() != nil:
		for method, cache := range p.funcs {
			if cache.pkg == h.pkg && method.Name() == "initHandlerCache" && ident(method).Receiver == ident(fn).Receiver {
				p.swaggerRoutes(cache)
				return true
			}
		}
	case h.pkg.Imports[goaHTTP] != nil && strings.HasPrefix(name, "Mount") && strings.HasSuffix(name, "Handler"):
		p.goaRoute(h)
		return true
	case h.pkg.Imports[gatewayRuntime] != nil && strings.HasPrefix(name, "Register") && (strings.HasSuffix(name, "HandlerClient") || strings.HasSuffix(name, "HandlerServer")):
		p.gatewayRoutes(h)
		return true
	}
	return false
}

func inspectCalls(n ast.Node, info *types.Info, visit func(*ast.CallExpr, *types.Func)) {
	if n == nil {
		return
	}
	ast.Inspect(n, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if fn := symbol(info, c.Fun); fn != nil {
				visit(c, fn)
			}
		}
		return true
	})
}
func (p *program) generatedFunction(pkg *types.Package, name string) (function, bool) {
	fn, _ := pkg.Scope().Lookup(name).(*types.Func)
	h, ok := p.funcs[fn]
	return h, ok && p.generated[fn]
}

func generatedBody(t types.Type, codec, source string) payload {
	if t != nil {
		t, _ = deref(t)
	}
	return payload{typ: t, media: jsonMedia, codec: codec, source: source}
}
func (p *program) swaggerRoutes(cache function) {
	info := cache.pkg.TypesInfo
	ast.Inspect(cache.decl.Body, func(n ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if !ok || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return true
		}
		path, ok := a.Lhs[0].(*ast.IndexExpr)
		if !ok {
			return true
		}
		method, ok := path.X.(*ast.IndexExpr)
		if !ok {
			return true
		}
		key, ok := method.X.(*ast.SelectorExpr)
		if !ok || key.Sel.Name != "handlers" {
			return true
		}
		makeHandler, ok := a.Rhs[0].(*ast.CallExpr)
		if !ok {
			return true
		}
		ctor := symbol(info, makeHandler.Fun)
		if ctor == nil || ctor.Pkg() != cache.pkg.Types || !p.generated[ctor] {
			return true
		}
		prefix := strings.TrimPrefix(ctor.Name(), "New")
		op := &route{method: literal(info, method.Index), path: literal(info, path.Index), source: p.pos(a)}
		if !isMethod(op.method) || op.path == "" {
			p.warn("DYNAMIC_ROUTE", a, "generated handler key is not constant")
			return false
		}
	responders:
		for fn, h := range p.funcs {
			if h.pkg != cache.pkg || !p.generated[fn] {
				continue
			}
			sel := ident(fn)
			switch {
			case sel.Name == "BindRequest" && sel.Receiver == prefix+"Params":
				inspectCalls(h.decl.Body, info, func(c *ast.CallExpr, fn *types.Func) {
					s := ident(fn)
					if s.Package != swaggerRuntime {
						return
					}
					switch {
					case s.Name == "Consume" && len(c.Args) == 2:
						body := generatedBody(info.TypeOf(c.Args[1]), swaggerRuntime, p.pos(c))
						op.request = &body
					case s.Name == "GetOK" && len(c.Args) == 1 && s.Receiver == "Values":
						op.params = append(op.params, param{name: literal(info, c.Args[0]), in: "query"})
					}
				})
			case sel.Name == "WriteResponse" && strings.HasPrefix(sel.Receiver, prefix):
				// Do not attribute GetAll's responders to Get.
				for _, other := range cache.pkg.Types.Scope().Names() {
					if longer, ok := strings.CutSuffix(other, "Params"); ok && len(longer) > len(prefix) && strings.HasPrefix(sel.Receiver, longer) {
						continue responders
					}
				}
				var t types.Type
				if st := fieldsOf(fn.Signature().Recv().Type()); st != nil {
					for v := range st.Fields() {
						if v.Name() == "Payload" {
							t = v.Type()
						}
					}
				}
				inspectCalls(h.decl.Body, info, func(c *ast.CallExpr, fn *types.Func) {
					if ident(fn) == (Selector{"net/http", "ResponseWriter", "WriteHeader"}) && len(c.Args) == 1 {
						resp := generatedBody(t, swaggerRuntime, p.pos(c))
						resp.code = literal(info, c.Args[0])
						op.responses = append(op.responses, resp)
					}
				})
			}
		}
		slices.SortFunc(op.responses, func(a, b payload) int { return strings.Compare(a.code, b.code) })
		p.routes = append(p.routes, op)
		return false
	})
}

func (p *program) swaggerField(field *Field) {
	for fn, decl := range p.funcs {
		if fn.Pkg() != field.Symbol.Pkg() || !p.generated[fn] || !strings.HasPrefix(fn.Name(), "validate") {
			continue
		}
		info := decl.pkg.TypesInfo
		inspectCalls(decl.decl.Body, info, func(c *ast.CallExpr, fn *types.Func) {
			s := ident(fn)
			if s.Package != "github.com/go-openapi/validate" || len(c.Args) < 3 || literal(info, c.Args[0]) != field.Name {
				return
			}
			matches := false
			ast.Inspect(c.Args[2], func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok && info.ObjectOf(sel.Sel) == field.Symbol {
					matches = true
				}
				return true
			})
			if !matches {
				return
			}
			switch s.Name {
			case "Required":
				field.Required = true
				if _, ptr := deref(field.Symbol.Type()); ptr {
					field.Nullable = false
				}
			case "MinLength":
				if len(c.Args) > 3 {
					p.applyLength(field, literal(info, c.Args[3]))
				}
			}
		})
	}
}

func (p *program) applyLength(field *Field, value string) {
	if n, err := strconv.Atoi(value); err == nil && n >= 0 {
		field.Schema["minLength"] = n
	}
}
