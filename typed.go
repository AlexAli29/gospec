package gospec

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"strings"
)

const humaPkg = "github.com/danielgtaylor/huma/v2"

func fieldsOf(t types.Type) *types.Struct {
	if t == nil {
		return nil
	}
	t, _ = deref(t)
	st, _ := t.Underlying().(*types.Struct)
	return st
}

// Read the instantiated handler signature rather than executing the Huma API.
func (f *frame) huma(c *ast.CallExpr, args []value) {
	if len(args) < 3 {
		return
	}
	spec := args[1].fields
	handler := args[2]
	fn, _ := handler.typ.(*types.Signature)
	op := &route{method: spec["Method"].text, path: spec["Path"].text, source: f.pos(c)}
	if fn == nil || fn.Params().Len() != 2 || fn.Results().Len() != 2 || !isMethod(op.method) || op.path == "" {
		f.warn("DYNAMIC_ROUTE", c, "unresolved typed registration")
		return
	}
	for i, v := range []types.Type{fn.Params().At(1).Type(), fn.Results().At(0).Type()} {
		st := fieldsOf(v)
		if st == nil {
			continue
		}
		for j := 0; j < st.NumFields(); j++ {
			field := st.Field(j)
			if field.Name() == "Body" {
				body := payload{media: jsonMedia, typ: field.Type(), source: f.location(field.Pos())}
				if i == 0 {
					op.request = &body
				} else {
					body.code = spec["DefaultStatus"].text
					if body.code == "" {
						body.code = "200"
					}
					op.responses = append(op.responses, body)
				}
			}
			if i == 0 {
				tag := reflect.StructTag(st.Tag(j))
				for _, in := range []string{"query", "cookie", "header"} {
					if name := tag.Get(in); name != "" {
						op.params = append(op.params, param{name: name, in: in, field: field, tag: string(tag), required: tag.Get("required") == "true"})
					}
				}
			}
		}
	}
	if len(op.responses) == 0 {
		status := spec["DefaultStatus"].text
		if status == "" {
			status = "204"
		}
		op.responses = append(op.responses, payload{code: status, source: op.source})
	}
	if h, ok := f.funcs[handler.fn]; ok {
		op.doc = strings.TrimSpace(h.decl.Doc.Text())
		ast.Inspect(h.decl.Body, func(n ast.Node) bool {
			ret, ok := n.(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 2 {
				return true
			}
			errExpr := ret.Results[1]
			if id, ok := errExpr.(*ast.Ident); ok && id.Name == "nil" {
				return false
			}
			failure := frame{program: f.program, pkg: h.pkg, env: f.globals}
			result := failure.eval(errExpr)
			if code := result.fields["Status"].text; code != "" {
				t, _ := deref(result.typ)
				op.responses = append(op.responses, payload{typ: t, media: jsonMedia, code: code, source: f.pos(errExpr)})
			} else {
				f.warn("ERROR_MAPPING", errExpr, "status error requires an explicit mapper")
			}
			return false
		})
	}
	f.routes = append(f.routes, op)
}

// A rejected empty string implies key presence for a zero-initialized input.
// Match the bound variable itself to avoid inheriting constraints from another
// value of the same type. Only disjunctions imply rejection independently.
func (f *frame) rejectedEmpty(test ast.Expr) {
	if f.op == nil || f.op.request == nil || f.op.request.target == nil {
		return
	}
	expr, ok := test.(*ast.BinaryExpr)
	if !ok {
		return
	}
	if expr.Op == token.LOR {
		f.rejectedEmpty(expr.X)
		f.rejectedEmpty(expr.Y)
		return
	}
	if expr.Op != token.EQL {
		return
	}
	sel, ok := expr.X.(*ast.SelectorExpr)
	if !ok {
		return
	}
	val, ok := expr.Y.(*ast.BasicLit)
	if !ok || val.Kind != token.STRING || val.Value != "\"\"" {
		return
	}
	obj, ok := sel.X.(*ast.Ident)
	if !ok || f.pkg.TypesInfo.ObjectOf(obj) != f.op.request.target {
		return
	}
	if v, ok := f.pkg.TypesInfo.ObjectOf(sel.Sel).(*types.Var); ok {
		body := f.op.request
		if body.nonempty == nil {
			body.nonempty = map[token.Pos]bool{}
		}
		body.nonempty[v.Pos()] = true
	}
}
