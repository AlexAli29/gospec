package gospec

import (
	"context"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"golang.org/x/tools/go/packages"
)

const gin = "github.com/gin-gonic/gin"
const jsonMedia = "application/json"

type payload struct {
	target      types.Object
	nonempty    map[token.Pos]bool
	codec       string
	literal     map[string]value
	code, media string
	typ         types.Type
	source      string
}
type param struct {
	vector, deep bool
	name, in     string
	field        *types.Var
	tag          string
	required     bool
}
type route struct {
	host                      string
	form                      Object
	multipart                 bool
	otherBodies               []payload
	auth                      []Requirement
	middleware                []value
	headers                   map[string]string
	method, path, source, doc string
	params                    []param
	request                   *payload
	responses                 []payload
}
type program struct {
	branches  int
	gateway   gatewayConfig
	generated map[*types.Func]bool
	wireNames map[*types.Named]string
	ogen      map[*types.Package]function
	ctx       context.Context
	config    *Builder
	visits    int
	stopped   bool
	globals   map[types.Object]value
	files     *token.FileSet
	funcs     map[*types.Func]function
	docs      map[token.Pos]string
	routes    []*route
	issues    []Diagnostic
}
type function struct {
	pkg  *packages.Package
	decl *ast.FuncDecl
}

func (p *program) pos(n ast.Node) string {
	return p.location(n.Pos())
}
func (p *program) location(pos token.Pos) string {
	loc := p.files.Position(pos)
	return fmt.Sprintf("%s:%d:%d", filepath.Base(loc.Filename), loc.Line, loc.Column)
}
func symbol(info *types.Info, e ast.Expr) *types.Func {
	var id *ast.Ident
	switch x := e.(type) {
	case *ast.SelectorExpr:
		id = x.Sel
	case *ast.Ident:
		id = x
	case *ast.IndexExpr:
		return symbol(info, x.X)
	case *ast.IndexListExpr:
		return symbol(info, x.X)
	}
	if id == nil {
		return nil
	}
	f, _ := info.ObjectOf(id).(*types.Func)
	if f != nil {
		return f.Origin()
	}
	return nil
}
func literal(info *types.Info, e ast.Expr) string {
	if v := info.Types[e].Value; v != nil {
		if v.Kind() == constant.String {
			return constant.StringVal(v)
		}
		return v.ExactString()
	}
	return ""
}
func (b *Builder) flags() []string {
	mode := "-mod=readonly"
	if _, err := os.Stat(filepath.Join(b.dir, "vendor", "modules.txt")); err == nil {
		mode = "-mod=vendor"
	}
	flags := []string{mode}
	if b.tags != "" {
		flags = append(flags, "-tags="+b.tags)
	}
	return flags
}
func analyze(ctx context.Context, b *Builder) (*program, error) {
	for _, a := range b.adapters {
		if err := a.validate(); err != nil {
			return nil, err
		}
	}
	p := &program{files: token.NewFileSet(), funcs: map[*types.Func]function{}, docs: map[token.Pos]string{}}
	cfg := &packages.Config{Dir: b.dir, Mode: packages.LoadSyntax, Context: ctx, Fset: p.files, BuildFlags: b.flags(), Tests: b.tests, Env: environment(os.Environ())}
	if b.tests {
		cfg.Mode |= packages.NeedForTest
	}
	// The loader can parse files on multiple goroutines. Discard the
	// partially typed package set on exhaustion so loading order cannot
	// decide which operations survive a budget failure.
	var bytesRead atomic.Int64
	maxBytes := int64(positive(b.limits.SourceBytes, 128<<20))
	cfg.ParseFile = func(fset *token.FileSet, path string, source []byte) (*ast.File, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if bytesRead.Add(int64(len(source))) > maxBytes {
			return nil, fmt.Errorf("source byte limit exceeded")
		}
		return parser.ParseFile(fset, path, source, parser.AllErrors|parser.ParseComments)
	}
	pkgs, err := b.load(cfg)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if bytesRead.Load() > maxBytes {
		p.config = b
		p.ctx = ctx
		p.issues = append(p.issues, diagnostic("LIMIT", filepath.Base(filepath.Clean(b.dir)), fmt.Sprintf("parsed source exceeded %d bytes, package set discarded", maxBytes), ""))
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	p.generated = map[*types.Func]bool{}
	p.wireNames = map[*types.Named]string{}
	p.ogen = map[*types.Package]function{}
	var all []function
	variants := map[string]bool{}
	if b.tests {
		// The internal test variant includes the regular declarations. Interpreting
		// both would register each production route twice.
		for _, pkg := range pkgs {
			if pkg.ForTest != "" && pkg.PkgPath == pkg.ForTest {
				variants[pkg.PkgPath] = true
			}
		}
	}
	for _, pkg := range pkgs {
		if pkg.ForTest == "" && variants[pkg.PkgPath] {
			continue
		}
		if b.tests && pkg.Name == "main" && strings.HasSuffix(pkg.PkgPath, ".test") && pkg.ForTest == "" {
			continue
		}
		for _, e := range pkg.Errors {
			p.issues = append(p.issues, diagnostic("LOAD", filepath.Base(e.Pos), e.Msg, ""))
		}
		for _, file := range pkg.Syntax {
			ast.Inspect(file, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.FuncDecl:
					if fn, ok := pkg.TypesInfo.Defs[x.Name].(*types.Func); ok && x.Body != nil {
						f := function{pkg, x}
						all = append(all, f)
						p.funcs[fn] = f
						if ast.IsGenerated(file) {
							p.generated[fn] = true
						}
						if fn.Name() == "ServeHTTP" && ast.IsGenerated(file) && pkg.Imports[ogenModule+"/uri"] != nil {
							for _, comment := range file.Comments {
								if strings.HasPrefix(comment.Text(), "Code generated by ogen,") {
									p.ogen[pkg.Types] = f
									break
								}
							}
						}
					}
				case *ast.Field:
					for _, id := range x.Names {
						p.docs[id.Pos()] = strings.TrimSpace(x.Doc.Text())
					}
				}
				return true
			})
		}
	}
	p.run(ctx, b, all)
	return p, ctx.Err()
}
