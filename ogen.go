package gospec

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const ogenModule = "github.com/ogen-go/ogen"

// Recover dispatch from the generated server, without loading the document
// used to generate it. Resolve the calls with go/types so changes in file names
// or the order of declarations do not affect discovery.
func (p *program) ogenRoutes(server function) {
	info := server.pkg.TypesInfo
	ast.Inspect(server.decl.Body, func(n ast.Node) bool {
		branch, ok := n.(*ast.CaseClause)
		if !ok {
			return true
		}
		for _, expr := range branch.List {
			method := literal(info, expr)
			if !isMethod(method) {
				continue
			}
			for _, stmt := range branch.Body {
				ast.Inspect(stmt, func(n ast.Node) bool {
					c, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					handler, ok := p.funcs[symbol(info, c.Fun)]
					if !ok || handler.pkg != server.pkg {
						return true
					}
					op := &route{method: method, source: p.pos(c)}
					p.ogenHandler(handler, op)
					if op.path != "" {
						p.routes = append(p.routes, op)
					}
					return false
				})
			}
		}
		return true
	})
}
func (p *program) ogenHandler(h function, op *route) {
	info := h.pkg.TypesInfo
	ast.Inspect(h.decl.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			if len(x.Lhs) == 1 && len(x.Rhs) == 1 {
				if sel, ok := x.Lhs[0].(*ast.SelectorExpr); ok && sel.Sel.Name == "Pattern" && isType(info.TypeOf(sel.X), "net/http.Request") {
					op.path = literal(info, x.Rhs[0])
				}
			}
		case *ast.CallExpr:
			fn := symbol(info, x.Fun)
			callee, ok := p.funcs[fn]
			if !ok || callee.pkg != h.pkg {
				return true
			}
			sig := fn.Signature()
			switch name := fn.Name(); {
			case strings.HasPrefix(name, "decode") && strings.HasSuffix(name, "Request") && sig.Results().Len() > 0:
				op.request = &payload{typ: sig.Results().At(0).Type(), codec: ogenModule, source: p.pos(x), media: jsonMedia}
			case strings.HasPrefix(name, "decode") && strings.HasSuffix(name, "Params"):
				ast.Inspect(callee.decl.Body, func(n ast.Node) bool {
					lit, ok := n.(*ast.CompositeLit)
					if ok && isType(info.TypeOf(lit), ogenModule+"/uri.QueryParameterDecodingConfig") {
						for _, e := range lit.Elts {
							if kv, ok := e.(*ast.KeyValueExpr); ok {
								if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "Name" {
									op.params = append(op.params, param{name: literal(info, kv.Value), in: "query"})
								}
							}
						}
					}
					return true
				})
			case strings.HasPrefix(name, "encode") && strings.HasSuffix(name, "Response") && sig.Params().Len() > 0:
				p.ogenWrites(callee.decl.Body, info, sig.Params().At(0).Type(), op)
			}
		}
		return true
	})
}
func isType(t types.Type, key string) bool {
	if t == nil {
		return false
	}
	t, _ = deref(t)
	return types.TypeString(t, nil) == key
}
func (p *program) ogenWrites(body ast.Node, info *types.Info, typ types.Type, op *route) {
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.TypeSwitchStmt:
			for _, stmt := range x.Body.List {
				branch := stmt.(*ast.CaseClause)
				for _, v := range branch.List {
					p.ogenWrites(branch, info, info.TypeOf(v), op)
				}
			}
			return false
		case *ast.CallExpr:
			if ident(symbol(info, x.Fun)) == (Selector{"net/http", "ResponseWriter", "WriteHeader"}) && len(x.Args) > 0 {
				code := literal(info, x.Args[0])
				if code == "" || typ == nil {
					p.warn("STATUS", x, "unresolved generated response")
					return false
				}
				t, _ := deref(typ)
				if code == "204" || code == "304" {
					t = nil
				}
				op.responses = append(op.responses, payload{typ: t, media: jsonMedia, code: code, source: p.pos(x), codec: ogenModule})
			}
		}
		return true
	})
}

// Inspect the generated optional-value container and its decoder. A plain
// value in an ogen JSON request is required unless its decoder allows omission.
func (p *program) ogenField(field *Field) {
	t := field.Symbol.Type()
	st := fieldsOf(t)
	if st != nil && st.NumFields() >= 2 && st.Field(0).Name() == "Value" && st.Field(1).Name() == "Set" {
		if obj, _, _ := types.LookupFieldOrMethod(t, true, nil, "IsSet"); obj != nil {
			field.Required = false
			field.Nullable = st.NumFields() > 2 && st.Field(2).Name() == "Null"
			return
		}
	}
	if !field.Input {
		return
	}
	for fn, decl := range p.funcs {
		if fn.Name() != "Decode" && fn.Name() != "Validate" || fn.Pkg() != field.Symbol.Pkg() {
			continue
		}
		info := decl.pkg.TypesInfo
		ast.Inspect(decl.decl.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CaseClause:
				if fn.Name() != "Decode" {
					break
				}
				assignment, required := false, false
				for _, stmt := range x.Body {
					ast.Inspect(stmt, func(n ast.Node) bool {
						if a, ok := n.(*ast.AssignStmt); ok {
							if a.Tok == token.OR_ASSIGN {
								required = true
							}
							for _, lhs := range a.Lhs {
								if sel, ok := lhs.(*ast.SelectorExpr); ok && info.ObjectOf(sel.Sel) == field.Symbol {
									assignment = true
								}
							}
						}
						return true
					})
				}
				if assignment && required {
					field.Required = true
				}
			case *ast.CallExpr:
				s := ident(symbol(info, x.Fun))
				if s.Package != ogenModule+"/validate" || s.Name != "Validate" || len(x.Args) != 1 {
					break
				}
				match := false
				ast.Inspect(x.Args[0], func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok && info.ObjectOf(id) == field.Symbol {
						match = true
					}
					return true
				})
				if match {
					ast.Inspect(x.Fun, func(n ast.Node) bool {
						if kv, ok := n.(*ast.KeyValueExpr); ok {
							if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "MinLength" && literal(info, kv.Value) == "1" {
								field.Schema["minLength"] = 1
							}
						}
						return true
					})
				}
			}
			return true
		})
	}
}
