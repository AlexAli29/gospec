package gospec

import (
	"context"
	"go/ast"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/packages"
	"maps"
	"strconv"
	"strings"
)

// Limits bounds the source bytes parsed and the interpreter work per build.
// Zero selects defaults. SourceBytes does not bound external compiler processes.
type Limits struct{ Steps, Depth, Variants, SourceBytes int }

func (b *Builder) Limits(l Limits) *Builder { b.limits = l; return b }

type value struct {
	fx                 *fxOption
	writer, localCodec bool
	auth               []Requirement
	known              bool
	axis               string
	stages             []value
	pattern            *routePattern
	pathValues         bool
	query              bool
	encoded            *payload
	requestBody        bool
	mux                *[]*route
	strip              string
	typ                types.Type
	text               string
	fn                 *types.Func
	recv               *value
	closure            *frame
	body               *ast.BlockStmt
	params             *ast.FieldList
	fields             map[string]value
	list               []value
	middleware         []value
}
type frame struct {
	splitDepth int
	media      string
	dispatch   *dispatch
	lastStatus string
	*program
	pkg       *packages.Package
	env       map[types.Object]value
	generics  map[*types.TypeParam]types.Type
	depth     int
	op        *route
	code      string
	committed bool
}

func (p *program) warn(code string, n ast.Node, msg string) {
	p.issues = append(p.issues, diagnostic(code, p.pos(n), msg, ""))
}
func (p *program) run(ctx context.Context, b *Builder, all []function) {
	p.ctx = ctx
	p.config = b
	p.globals = map[types.Object]value{}
	called := map[*types.Func]bool{}
	initialized := map[*packages.Package]bool{}
	for _, f := range all {
		if !initialized[f.pkg] {
			initialized[f.pkg] = true
			g := frame{program: p, pkg: f.pkg, env: p.globals}
			for _, init := range f.pkg.TypesInfo.InitOrder {
				v := g.eval(init.Rhs)
				if len(init.Lhs) == 1 {
					p.globals[init.Lhs[0]] = v
				}
			}
		}
		ast.Inspect(f.decl.Body, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				target := symbol(f.pkg.TypesInfo, c.Fun)
				called[target] = true
				if s := ident(target); s.Package == "go.uber.org/fx" && (s.Name == "Invoke" || s.Name == "Provide") {
					for _, arg := range c.Args {
						called[symbol(f.pkg.TypesInfo, arg)] = true
					}
				}
			}
			return true
		})
	}
	hasMain := false
	for _, f := range all {
		if f.pkg.Name == "main" && f.decl.Name.Name == "main" {
			hasMain = true
		}
	}
	for _, f := range all {
		if hasMain && f.decl.Name.Name != "init" && !(f.pkg.Name == "main" && f.decl.Name.Name == "main") && !b.tests {
			continue
		}
		fn, _ := f.pkg.TypesInfo.Defs[f.decl.Name].(*types.Func)
		if called[fn] || p.stopped {
			continue
		}
		g := frame{program: p, pkg: f.pkg, env: maps.Clone(p.globals)}
		g.block(f.decl.Body)
	}
}
func (f *frame) step(n ast.Node) bool {
	if f.stopped {
		return false
	}
	f.visits++
	l := f.config.limits
	if f.ctx.Err() != nil {
		f.stopped = true
		return false
	}
	if f.visits > positive(l.Steps, 1000000) {
		f.warn("LIMIT", n, "analysis step budget exceeded; remaining operations unknown")
		f.stopped = true
		return false
	}
	return true
}
func positive(v, d int) int {
	if v > 0 {
		return v
	}
	return d
}
func (f *frame) bind(e ast.Expr, v value) {
	if id, ok := e.(*ast.Ident); ok && id.Name != "_" {
		if obj := f.pkg.TypesInfo.ObjectOf(id); obj != nil {
			f.env[obj] = v
		}
	}
}
func (f *frame) block(b *ast.BlockStmt) (value, bool) {
	if b != nil {
		for i, s := range b.List {
			if branch, ok := s.(*ast.IfStmt); ok && i+1 < len(b.List) && f.splitRequired(branch) {
				return f.split(branch, b.List[i+1:])
			}
			if v, stop := f.stmt(s); stop {
				return v, true
			}
		}
	}
	return value{}, false
}
func (f *frame) stmt(s ast.Stmt) (value, bool) {
	if s == nil || !f.step(s) {
		return value{}, false
	}
	switch x := s.(type) {
	case *ast.BlockStmt:
		return f.block(x)
	case *ast.ExprStmt:
		f.eval(x.X)
	case *ast.AssignStmt:
		var vs []value
		for _, e := range x.Rhs {
			vs = append(vs, f.eval(e))
		}
		if len(vs) == 1 && len(x.Lhs) > 1 {
			vs = vs[0].list
		}
		for i, l := range x.Lhs {
			if i < len(vs) {
				f.bind(l, vs[i])
			}
		}
	case *ast.DeclStmt:
		if gen, ok := x.Decl.(*ast.GenDecl); ok {
			for _, spec := range gen.Specs {
				if a, ok := spec.(*ast.ValueSpec); ok {
					for i, e := range a.Values {
						if i < len(a.Names) {
							f.bind(a.Names[i], f.eval(e))
						}
					}
				}
			}
		}
	case *ast.ReturnStmt:
		var v value
		for _, e := range x.Results {
			v.list = append(v.list, f.eval(e))
		}
		if len(v.list) == 1 {
			return v.list[0], true
		}
		return v, true
	case *ast.IfStmt:
		f.stmt(x.Init)
		cond := f.eval(x.Cond)
		if cond.text == "true" {
			return f.block(x.Body)
		}
		if cond.text == "false" {
			return f.stmt(x.Else)
		}
		branch := *f
		branch.env = maps.Clone(f.env)
		prev := 0
		if f.op != nil {
			prev = len(f.op.responses)
		}
		_, exits := branch.block(x.Body)
		if exits {
			if f.op != nil && prev == len(f.op.responses) && branch.code != "" && !branch.committed {
				f.op.responses = append(f.op.responses, payload{code: branch.code, source: f.pos(x)})
			}
			if f.op != nil && len(f.op.responses) > prev && strings.HasPrefix(f.op.responses[prev].code, "4") {
				f.rejectedEmpty(x.Cond)
				f.rejectedAuth(x.Cond, f.op.responses[prev].code)
			}
			return f.stmt(x.Else)
		}
		branch = *f
		branch.env = maps.Clone(f.env)
		branch.stmt(x.Else)
	case *ast.RangeStmt:
		vals := f.eval(x.X).list
		if len(vals) == 0 {
			branch := *f
			branch.env = maps.Clone(f.env)
			branch.block(x.Body)
		}
		for i, v := range vals {
			if i >= positive(f.config.limits.Variants, 16384) {
				f.warn("LIMIT", s, "range variants truncated")
				break
			}
			f.bind(x.Key, value{text: strconv.Itoa(i)})
			f.bind(x.Value, v)
			f.block(x.Body)
		}
	case *ast.ForStmt:
		f.stmt(x.Init)
		f.eval(x.Cond)
		f.block(x.Body)
	case *ast.SwitchStmt:
		f.stmt(x.Init)
		if f.dispatchSwitch(x) {
			break
		}
		f.eval(x.Tag)
		for _, cl := range x.Body.List {
			branch := *f
			branch.env = maps.Clone(f.env)
			branch.block(&ast.BlockStmt{List: cl.(*ast.CaseClause).Body})
		}
	case *ast.GoStmt:
		f.eval(x.Call)
	case *ast.DeferStmt:
		f.eval(x.Call)
	}
	return value{}, false
}
func (f *frame) specialize(t types.Type) types.Type {
	if len(f.generics) == 0 {
		return t
	}
	switch x := t.(type) {
	case *types.TypeParam:
		if v := f.generics[x]; v != nil {
			return v
		}
	case *types.Named:
		if x.TypeArgs().Len() > 0 {
			var args []types.Type
			for a := range x.TypeArgs().Types() {
				args = append(args, f.specialize(a))
			}
			if v, err := types.Instantiate(nil, x.Origin(), args, false); err == nil {
				return v
			}
		}
	case *types.Slice:
		return types.NewSlice(f.specialize(x.Elem()))
	case *types.Pointer:
		return types.NewPointer(f.specialize(x.Elem()))
	}
	return t
}
func (f *frame) eval(e ast.Expr) value {
	if e == nil || !f.step(e) {
		return value{}
	}
	info := f.pkg.TypesInfo
	out := value{typ: f.specialize(info.TypeOf(e)), text: literal(info, e), known: info.Types[e].Value != nil}
	switch x := e.(type) {
	case *ast.Ident:
		if v, ok := f.env[info.ObjectOf(x)]; ok {
			return v
		}
		out.fn = symbol(info, x)
	case *ast.SelectorExpr:
		base := f.eval(x.X)
		f.requestSelector(x, &out)
		if x.Sel.Name == "Body" && base.typ != nil {
			if sel := info.Selections[x]; sel != nil && sel.Kind() == types.FieldVal {
				t := sel.Recv()
				path := sel.Index()
				for _, i := range path[:len(path)-1] {
					st := fieldsOf(t)
					if st == nil || i >= st.NumFields() {
						break
					}
					t = st.Field(i).Type()
				}
				out.requestBody = isType(t, "net/http.Request")
			}
		}
		if v, ok := base.fields[x.Sel.Name]; ok {
			return v
		}
		if base.fields != nil && out.typ != nil {
			if basic, ok := out.typ.Underlying().(*types.Basic); ok && basic.Kind() == types.String {
				out.known = true
			}
		}
		out.fn = symbol(info, x)
		if sel := info.Selections[x]; sel != nil && sel.Kind() == types.MethodVal && base.typ != nil && ident(out.fn).Package != "net/http" {
			if actual, _, _ := types.LookupFieldOrMethod(base.typ, true, f.pkg.Types, x.Sel.Name); actual != nil {
				if method, ok := actual.(*types.Func); ok {
					out.fn = method.Origin()
				}
			}
		}
		out.recv = &base
	case *ast.IndexExpr:
		out.fn = symbol(info, e)
		f.index(x, &out)
	case *ast.IndexListExpr:
		out.fn = symbol(info, e)
	case *ast.ParenExpr:
		return f.eval(x.X)
	case *ast.StarExpr, *ast.UnaryExpr:
		if u, ok := x.(*ast.UnaryExpr); ok {
			v := f.eval(u.X)
			v.typ = out.typ
			return v
		}
	case *ast.BinaryExpr:
		left, right := f.eval(x.X), f.eval(x.Y)
		if x.Op == token.ADD && out.text == "" && (left.known || left.text != "") && (right.known || right.text != "") {
			out.text = left.text + right.text
			out.known = true
		}
	case *ast.FuncLit:
		out.closure = f
		out.body = x.Body
		out.params = x.Type.Params
	case *ast.CompositeLit:
		if out.typ == nil {
			return out
		}
		st, _ := out.typ.Underlying().(*types.Struct)
		out.fields = map[string]value{}
		for i, a := range x.Elts {
			if kv, ok := a.(*ast.KeyValueExpr); ok {
				v := f.eval(kv.Value)
				if id, ok := kv.Key.(*ast.Ident); ok && st != nil {
					out.fields[id.Name] = v
				} else {
					out.list = append(out.list, v)
				}
			} else {
				v := f.eval(a)
				if st != nil && i < st.NumFields() {
					out.fields[st.Field(i).Name()] = v
				} else {
					out.list = append(out.list, v)
				}
			}
		}
	case *ast.CallExpr:
		fn := f.eval(x.Fun)
		var args []value
		for i, a := range x.Args {
			v := f.eval(a)
			if x.Ellipsis.IsValid() && i == len(x.Args)-1 {
				args = append(args, v.list...)
			} else {
				args = append(args, v)
			}
		}
		if info.Types[x.Fun].IsType() && len(args) == 1 {
			v := args[0]
			v.typ = out.typ
			return v
		}
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok && len(args) > 0 {
			if s := info.Selections[sel]; s != nil && s.Kind() == types.MethodExpr {
				fn.recv = &args[0]
				args = args[1:]
			}
		}
		if v, ok := f.httpCall(x, fn, args); ok {
			if v.typ == nil {
				v.typ = out.typ
			}
			return v
		}
		if v, ok := f.invoke(x, fn, args, f.op); ok {
			if v.typ == nil {
				v.typ = out.typ
			}
			return v
		}
	}
	return out
}

func (f *frame) invoke(site *ast.CallExpr, fn value, args []value, op *route) (value, bool) {
	if len(fn.stages) > 0 {
		for _, stage := range fn.stages {
			if _, ok := f.invoke(site, stage, nil, op); !ok {
				return value{}, false
			}
		}
		return value{}, true
	}
	child := *f
	child.depth++
	child.op = op
	if child.depth > positive(f.config.limits.Depth, 40) {
		f.warn("LIMIT", site, "call depth exceeded")
		return value{}, false
	}
	params, body := fn.params, fn.body
	if fn.closure != nil {
		child.env = maps.Clone(fn.closure.env)
		child.pkg = fn.closure.pkg
	} else if target, ok := f.funcs[fn.fn]; ok {
		child.pkg = target.pkg
		child.env = maps.Clone(f.globals)
		params = target.decl.Type.Params
		body = target.decl.Body
		if fn.recv != nil && target.decl.Recv != nil {
			for _, id := range target.decl.Recv.List[0].Names {
				child.bind(id, *fn.recv)
			}
		}
		sig := fn.fn.Signature()
		if sig.TypeParams().Len() > 0 {
			child.generics = map[*types.TypeParam]types.Type{}
			if actual, ok := f.pkg.TypesInfo.TypeOf(site.Fun).(*types.Signature); ok && actual.Params().Len() == sig.Params().Len() {
				for i := 0; i < sig.Params().Len(); i++ {
					if p, ok := sig.Params().At(i).Type().(*types.TypeParam); ok {
						child.generics[p] = f.specialize(actual.Params().At(i).Type())
					}
				}
			}
		}
	} else {
		return value{}, false
	}
	if op != nil && op != f.op {
		child.media = ""
		child.code = ""
		child.committed = false
	}
	i := 0
	if params != nil {
		for _, a := range params.List {
			for _, name := range a.Names {
				if i < len(args) {
					if _, ok := a.Type.(*ast.Ellipsis); ok {
						child.bind(name, value{list: args[i:]})
					} else {
						child.bind(name, args[i])
					}
				}
				i++
			}
		}
	}
	v, _ := child.block(body)
	if op != f.op {
		f.lastStatus = child.code
	}
	if op == f.op {
		f.media = child.media
		f.code = child.code
		f.committed = child.committed
	}
	return v, true
}
func receiver(t types.Type) string {
	if t == nil {
		return ""
	}
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	if n, ok := t.(*types.Named); ok {
		return n.Obj().Name()
	}
	return strings.TrimPrefix(t.String(), "*")
}
