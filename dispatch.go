package gospec

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"strings"
)

// dispatch identifies method/path decisions made by a handler without an
// external routing DSL. Only values derived from request symbols qualify.
type dispatch struct{ path, method string }

func (f *frame) matchBranch(expr ast.Expr) (axis, match string) {
	switch x := expr.(type) {
	case *ast.BinaryExpr:
		if x.Op != token.EQL {
			return
		}
		left, right := f.eval(x.X), f.eval(x.Y)
		if left.axis != "" {
			return left.axis, right.text
		}
		return right.axis, left.text
	case *ast.CallExpr:
		fn := ident(symbol(f.pkg.TypesInfo, x.Fun))
		if fn.Package == "strings" && fn.Name == "HasPrefix" && len(x.Args) == 2 && f.eval(x.Args[0]).axis == "path" {
			return "path", f.eval(x.Args[1]).text
		}
	}
	return
}
func (f *frame) dispatchSwitch(x *ast.SwitchStmt) bool {
	if f.dispatch == nil || f.op != nil {
		return false
	}
	tag := f.eval(x.Tag).axis
	if x.Tag != nil && tag == "" {
		return false
	}
	matched := false
	for _, stmt := range x.Body.List {
		c := stmt.(*ast.CaseClause)
		for _, expr := range c.List {
			axis, label := tag, ""
			if tag == "" {
				axis, label = f.matchBranch(expr)
			} else {
				label = literal(f.pkg.TypesInfo, expr)
			}
			child := *f
			child.env = maps.Clone(f.env)
			d := *f.dispatch
			switch axis {
			case "path":
				if !strings.HasPrefix(label, "/") {
					continue
				}
				d.path = label
			case "method":
				if !isMethod(label) {
					continue
				}
				d.method = label
			default:
				continue
			}
			matched = true
			child.dispatch = &d
			if d.path != "" && d.method != "" {
				child.op = &route{path: d.path, method: d.method, source: f.pos(expr), headers: map[string]string{}}
				child.committed = false
				child.code = ""
			}
			child.block(&ast.BlockStmt{List: c.Body})
			if child.op != nil {
				if len(child.op.responses) == 0 && child.code != "" {
					child.op.responses = append(child.op.responses, payload{code: child.code, source: child.op.source})
				}
				f.routes = append(f.routes, child.op)
			}
		}
	}
	return matched
}
func (f *frame) dispatchHandler(site *ast.CallExpr, h value, path string) bool {
	if f.dispatch != nil || f.op != nil {
		return false
	}
	branch := *f
	branch.dispatch = &dispatch{path: path}
	n := len(f.routes)
	branch.invoke(site, h, nil, nil)
	return len(f.routes) > n
}

func (f *frame) requestSelector(e *ast.SelectorExpr, out *value) {
	if f.dispatch == nil {
		return
	}
	sel := f.pkg.TypesInfo.Selections[e]
	if sel == nil || sel.Kind() != types.FieldVal {
		return
	}
	t, _ := deref(sel.Recv())
	switch types.TypeString(t, nil) {
	case "net/http.Request":
		if e.Sel.Name == "Method" {
			out.axis = "method"
		}
	case "net/url.URL":
		if e.Sel.Name == "Path" {
			out.axis = "path"
		}
	}
}
func (f *frame) transportCall(c *ast.CallExpr, s Selector, base value, args []value) (value, bool) {
	if s.Package == "github.com/go-kit/kit/transport/http" && s.Name == "NewServer" && len(args) >= 3 {
		return value{stages: []value{args[1], args[0], args[2]}}, true
	}
	if s.Package == fastPkg && s.Receiver == "RequestCtx" {
		switch s.Name {
		case "PostBody":
			return value{requestBody: true}, true
		case "Method":
			return value{axis: "method"}, true
		case "Path":
			return value{axis: "path"}, true
		case "QueryArgs":
			return value{query: true}, true
		case "SetStatusCode":
			if f.op != nil && len(args) > 0 {
				f.code = f.resolveStatus(c, args[0].text)
			}
			return value{}, true
		case "SetBody":
			if f.op != nil && len(args) > 0 {
				if body := args[0].encoded; body != nil {
					f.emit(c, f.code, body.media, body.typ, body.literal)
				} else {
					f.emit(c, f.code, "application/octet-stream", args[0].typ, nil)
				}
			}
			return value{}, true
		}
	}
	if s.Package == fastPkg && s.Receiver == "Args" && s.Name == "Peek" && base.query && len(args) > 0 && f.op != nil {
		f.op.params = append(f.op.params, param{name: args[0].text, in: "query"})
		return value{}, true
	}
	if f.dispatch != nil && len(args) > 0 && (s == (Selector{"net/http", "Request", "SetPathValue"}) || s == (Selector{fastPkg, "RequestCtx", "SetUserValue"})) {
		if name := args[0].text; name != "" && strings.HasSuffix(f.dispatch.path, "/") {
			f.dispatch.path += "{" + name + "}"
		}
		return value{}, true
	}
	if (s.Package == "net/http" || s.Package == fastPkg) && s.Name == "Serve" && s.Receiver == "" && len(args) > 1 {
		f.dispatchHandler(c, args[1], "")
		return value{}, true
	}
	return value{}, false
}
