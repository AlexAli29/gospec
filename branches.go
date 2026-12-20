package gospec

import (
	"go/ast"
	"go/token"
	"maps"
)

// Keep the continuation paired with each outgoing environment. Joining a
// status variable and an interface payload separately would invent impossible
// status/body combinations. Branches ending in return already have no tail.
func (f *frame) splitRequired(stmt *ast.IfStmt) bool {
	if f.op == nil {
		return false
	}
	changed := false
	inspect := func(block *ast.BlockStmt) {
		if block == nil || len(block.List) == 0 {
			return
		}
		if _, exits := block.List[len(block.List)-1].(*ast.ReturnStmt); exits {
			return
		}
		for _, s := range block.List {
			switch x := s.(type) {
			case *ast.AssignStmt:
				if x.Tok == token.DEFINE {
					continue
				}
				for _, lhs := range x.Lhs {
					if v, ok := lhs.(*ast.Ident); ok && v.Name != "_" {
						changed = true
					}
				}
			case *ast.ExprStmt:
				if call, ok := x.X.(*ast.CallExpr); ok {
					sym := ident(symbol(f.pkg.TypesInfo, call.Fun))
					if sym.Package == "net/http" && (sym.Receiver == "ResponseWriter" || sym.Receiver == "Header") {
						changed = true
					}
				}
			}
		}
	}
	inspect(stmt.Body)
	if other, ok := stmt.Else.(*ast.BlockStmt); ok {
		inspect(other)
	}
	return changed
}

func (f *frame) split(stmt *ast.IfStmt, tail []ast.Stmt) (value, bool) {
	f.stmt(stmt.Init)
	condition := f.eval(stmt.Cond)
	if condition.text == "true" || condition.text == "false" {
		selected := stmt.Else
		if condition.text == "true" {
			selected = stmt.Body
		}
		if v, exit := f.stmt(selected); exit {
			return v, true
		}
		return f.block(&ast.BlockStmt{List: tail})
	}
	if f.branches >= positive(f.config.limits.Variants, 16384) || f.splitDepth >= positive(f.config.limits.Depth, 40) {
		f.warn("LIMIT", stmt, "conditional flow truncated")
		return value{}, true
	}
	f.branches++
	var result value
	for _, body := range []ast.Stmt{stmt.Body, stmt.Else} {
		path := *f
		path.splitDepth++
		path.env = maps.Clone(f.env)
		before := len(f.op.responses)
		v, exit := path.stmt(body)
		if !exit {
			v, _ = path.block(&ast.BlockStmt{List: tail})
		}
		if path.code != "" && !path.committed && before == len(f.op.responses) {
			f.op.responses = append(f.op.responses, payload{code: path.code, source: f.pos(stmt)})
		}
		result = v
	}
	return result, true
}
