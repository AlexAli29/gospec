package gospec

import (
	"go/ast"
	"go/types"
	"strconv"
	"strings"
)

type gatewayConfig struct {
	server                    map[string]types.Type
	forward, rewrite, failure function
}

func (f *frame) gatewayCall(fn *types.Func, args []value) {
	s := ident(fn)
	if s.Package == gatewayRuntime && len(args) == 1 {
		callback := f.funcs[args[0].fn]
		switch s.Name {
		case "WithErrorHandler":
			f.gateway.failure = callback
		case "WithForwardResponseOption":
			f.gateway.forward = callback
		case "WithForwardResponseRewriter":
			f.gateway.rewrite = callback
		}
	}
	if len(args) == 2 && strings.HasPrefix(s.Name, "Register") && strings.HasSuffix(s.Name, "Server") && f.generated[fn] && isType(fn.Signature().Params().At(0).Type(), "google.golang.org/grpc.ServiceRegistrar") {
		if f.gateway.server == nil {
			f.gateway.server = map[string]types.Type{}
		}
		f.gateway.server[strings.TrimSuffix(strings.TrimPrefix(s.Name, "Register"), "Server")] = args[1].typ
	}
}
func (p *program) gatewayRoutes(h function) {
	info := h.pkg.TypesInfo
	inspectCalls(h.decl.Body, info, func(c *ast.CallExpr, fn *types.Func) {
		if ident(fn) != (Selector{gatewayRuntime, "ServeMux", "Handle"}) || len(c.Args) != 3 {
			return
		}
		op := &route{source: p.pos(c), method: literal(info, c.Args[0])}
		var rpc string
		var binding function
		inspectCalls(c.Args[2], info, func(call *ast.CallExpr, fn *types.Func) {
			sel := ident(fn)
			if sel.Package == gatewayRuntime {
				if sel.Name == "WithHTTPPathPattern" && len(call.Args) == 1 {
					op.path = literal(info, call.Args[0])
				}
				if (sel.Name == "AnnotateContext" || sel.Name == "AnnotateIncomingContext") && len(call.Args) >= 4 {
					rpc = literal(info, call.Args[3])
				}
			} else if fn.Pkg() == h.pkg.Types && strings.HasPrefix(strings.TrimPrefix(fn.Name(), "local_"), "request_") {
				binding = p.funcs[fn]
			}
		})
		if !isMethod(op.method) || op.path == "" || binding.decl == nil || rpc == "" {
			p.warn("DYNAMIC_ROUTE", c, "unresolved grpc-gateway binding")
			return
		}
		service, method, _ := strings.Cut(strings.TrimPrefix(rpc, "/"), "/")
		service = service[strings.LastIndexByte(service, '.')+1:]
		var response types.Type
		inspectCalls(binding.decl.Body, info, func(call *ast.CallExpr, fn *types.Func) {
			s := ident(fn)
			if s.Package == gatewayRuntime && s.Name == "PopulateQueryParameters" && len(call.Args) > 0 {
				if st := fieldsOf(info.TypeOf(call.Args[0])); st != nil {
					for _, v := range fields(st) {
						if !strings.Contains(op.path, "{"+v.name+"}") {
							op.params = append(op.params, param{name: v.name, in: "query"})
						}
					}
				}
			}
			if s.Package == gatewayRuntime && s.Name == "Decode" && len(call.Args) == 1 {
				body := generatedBody(info.TypeOf(call.Args[0]), gatewayRuntime, p.pos(call))
				body.typ, _ = deref(body.typ)
				op.request = &body
			}
			if fn.Pkg() == h.pkg.Types && s.Name == method && fn.Signature().Results().Len() == 2 {
				response = fn.Signature().Results().At(0).Type()
			}
		})
		code := p.gateway.status(rpc)
		if code == "204" {
			response = nil
		} else if response != nil {
			response = p.gateway.project(response)
		}
		out := generatedBody(response, gatewayRuntime, p.pos(c))
		out.code = code
		op.responses = append(op.responses, out)
		if impl := p.gateway.server[service]; impl != nil {
			obj, _, _ := types.LookupFieldOrMethod(impl, true, nil, method)
			if fn, ok := obj.(*types.Func); ok {
				p.gatewayErrors(fn, op)
			}
		}
		p.routes = append(p.routes, op)
	})
}

func (g gatewayConfig) status(rpc string) string {
	code := "200"
	h := g.forward
	if h.decl == nil {
		return code
	}
	info := h.pkg.TypesInfo
	ast.Inspect(h.decl.Body, func(n ast.Node) bool {
		if branch, ok := n.(*ast.CaseClause); ok {
			for _, expr := range branch.List {
				if literal(info, expr) == rpc {
					inspectCalls(branch, info, func(c *ast.CallExpr, fn *types.Func) {
						if ident(fn) == (Selector{"net/http", "ResponseWriter", "WriteHeader"}) && len(c.Args) == 1 {
							code = literal(info, c.Args[0])
						}
					})
				}
			}
		}
		return true
	})
	return code
}
func (g gatewayConfig) project(t types.Type) types.Type {
	h := g.rewrite
	if h.decl == nil {
		return t
	}
	info := h.pkg.TypesInfo
	var result types.Type
	ast.Inspect(h.decl.Body, func(n ast.Node) bool {
		if branch, ok := n.(*ast.CaseClause); ok {
			for _, expr := range branch.List {
				if types.Identical(info.TypeOf(expr), t) {
					for _, stmt := range branch.Body {
						if r, ok := stmt.(*ast.ReturnStmt); ok && len(r.Results) == 2 {
							result = info.TypeOf(r.Results[0])
						}
					}
				}
			}
		}
		return true
	})
	if result != nil {
		return result
	}
	return t
}
func (p *program) gatewayErrors(fn *types.Func, op *route) {
	h := p.funcs[fn]
	failure := p.gateway.failure
	if h.decl == nil || failure.decl == nil {
		return
	}
	var problem types.Type
	standard := false
	inspectCalls(failure.decl.Body, failure.pkg.TypesInfo, func(c *ast.CallExpr, fn *types.Func) {
		switch ident(fn) {
		case Selector{"encoding/json", "Encoder", "Encode"}:
			if len(c.Args) == 1 {
				problem = failure.pkg.TypesInfo.TypeOf(c.Args[0])
			}
		case Selector{gatewayRuntime, "", "HTTPStatusFromCode"}:
			standard = true
		}
	})
	if !standard || problem == nil {
		return
	}
	// grpc-gateway's HTTPStatusFromCode uses the canonical gRPC code ordering.
	codes := []string{"200", "499", "500", "400", "504", "404", "409", "403", "429", "400", "409", "400", "501", "500", "503", "500", "401"}
	info := h.pkg.TypesInfo
	inspectCalls(h.decl.Body, info, func(c *ast.CallExpr, fun *types.Func) {
		s := ident(fun)
		if s.Package != "google.golang.org/grpc/status" || (s.Name != "Error" && s.Name != "Errorf") || len(c.Args) == 0 {
			return
		}
		v := info.Types[c.Args[0]].Value
		if v == nil {
			return
		}
		for n, code := range codes {
			if v.ExactString() != strconv.Itoa(n) {
				continue
			}
			resp := generatedBody(problem, gatewayRuntime, p.pos(c))
			resp.code = code
			op.responses = append(op.responses, resp)
		}
	})
	if op.request != nil && fn.Signature().Params().Len() >= 2 {
		op.request.target = fn.Signature().Params().At(1)
		f := frame{program: p, pkg: h.pkg, op: op}
		ast.Inspect(h.decl.Body, func(n ast.Node) bool {
			if b, ok := n.(*ast.IfStmt); ok && len(b.Body.List) > 0 {
				if ret, ok := b.Body.List[len(b.Body.List)-1].(*ast.ReturnStmt); ok && len(ret.Results) == 2 {
					inspectCalls(ret, info, func(c *ast.CallExpr, fn *types.Func) {
						if ident(fn).Package == "google.golang.org/grpc/status" && len(c.Args) > 0 && literal(info, c.Args[0]) == "3" {
							f.rejectedEmpty(b.Cond)
						}
					})
				}
			}
			return true
		})
	}
}
