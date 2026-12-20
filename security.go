package gospec

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"
)

// Credential describes one credential, never a credential value. Definition
// is the OpenAPI 3 Security Scheme Object. Scopes belong to the requirement.
type Credential struct {
	ID         string
	Definition Object
	Scopes     []string
}

// Requirement is a conjunction. Multiple requirements are alternatives.
// An empty conjunction explicitly permits an anonymous request.
type Requirement []Credential

// Operation exposes the normalized method, path, source and operation object
// before dialect conversion. Rules run in registration order.
type Operation struct {
	Method, Path, Source string
	Definition           Object
}
type OperationRule struct {
	Name  string
	Apply func(context.Context, *Operation) error
}

func (b *Builder) Operations(rules ...OperationRule) *Builder {
	b.operations = append(b.operations, rules...)
	return b
}

func validScheme(s Object, legacy bool) bool {
	switch str(s["type"]) {
	case "apiKey":
		return str(s["name"]) != "" && (s["in"] == "header" || s["in"] == "query" || !legacy && s["in"] == "cookie")
	case "http":
		return !legacy && str(s["scheme"]) != ""
	case "basic":
		return legacy
	case "openIdConnect":
		return !legacy && str(s["openIdConnectUrl"]) != ""
	case "mutualTLS":
		return !legacy
	case "oauth2":
		if legacy {
			return str(s["flow"]) != "" && object(s["scopes"]) != nil
		}
		flows := object(s["flows"])
		if len(flows) == 0 {
			return false
		}
		for kind, v := range flows {
			flow := object(v)
			if object(flow["scopes"]) == nil {
				return false
			}
			switch kind {
			case "implicit", "authorizationCode":
				if str(flow["authorizationUrl"]) == "" {
					return false
				}
			case "password", "clientCredentials":
			default:
				return false
			}
			if kind != "implicit" && str(flow["tokenUrl"]) == "" {
				return false
			}
		}
		return true
	}
	return false
}
func validateSecurity(owner, defs Object, legacy bool) error {
	raw, ok := owner["security"]
	if !ok {
		return nil
	}
	if array(raw) == nil {
		return fmt.Errorf("security must be an array of alternatives")
	}
	for _, alt := range array(raw) {
		if object(alt) == nil {
			return fmt.Errorf("security requirement must be an object")
		}
		for name, values := range object(alt) {
			def := object(defs[name])
			if def == nil || array(values) == nil {
				return fmt.Errorf("undefined security scheme or invalid scope list %q", name)
			}
			seen := map[string]bool{}
			for _, v := range array(values) {
				scope := str(v)
				if scope == "" || seen[scope] {
					return fmt.Errorf("invalid or duplicate scope in %s", name)
				}
				seen[scope] = true
				if def["type"] == "oauth2" {
					_, found := object(def["scopes"])[scope]
					for _, flow := range object(def["flows"]) {
						if _, ok := object(object(flow)["scopes"])[scope]; ok {
							found = true
						}
					}
					if !found {
						return fmt.Errorf("undefined OAuth scope %s for %s", scope, name)
					}
				}
			}
		}
	}
	return nil
}
func (p *program) require(op *route, alternatives []Requirement, source ast.Node) {
	if len(alternatives) == 0 {
		return
	}
	left := op.auth
	if len(left) == 0 {
		left = []Requirement{{}}
	}
	var result []Requirement
	for _, a := range left {
		for _, b := range alternatives {
			if len(result) >= positive(p.config.limits.Variants, 16384) {
				p.warn("LIMIT", source, "authorization alternatives exceeded budget")
				return
			}
			result = append(result, append(slices.Clone(a), b...))
		}
	}
	op.auth = result
}
func (p *program) renderSecurity(op *route, dest, components Object) error {
	if len(op.auth) == 0 {
		return nil
	}
	defs := object(components["securitySchemes"])
	if defs == nil {
		defs = Object{}
		components["securitySchemes"] = defs
	}
	var alternatives []Object
	for _, set := range op.auth {
		group := Object{}
		for _, cred := range set {
			if prev, ok := defs[cred.ID]; ok && !reflect.DeepEqual(prev, cred.Definition) {
				return fmt.Errorf("conflicting definitions of security scheme %s", cred.ID)
			}
			defs[cred.ID] = cred.Definition
			scopes, _ := group[cred.ID].([]string)
			for _, scope := range cred.Scopes {
				if !slices.Contains(scopes, scope) {
					scopes = append(scopes, scope)
				}
			}
			if scopes == nil {
				scopes = []string{}
			}
			group[cred.ID] = scopes
		}
		alternatives = append(alternatives, group)
	}
	dest["security"] = alternatives
	return nil
}

func (f *frame) middleware(site *ast.CallExpr, v value, op *route) {
	sym := ident(v.fn)
	auth := v.auth
	for _, a := range f.config.adapters {
		if a.Symbol == sym && a.Action == Authorize {
			auth = a.Security
		}
	}
	f.require(op, auth, site)
	if sym.Package == gin && (sym.Name == "BasicAuth" || sym.Name == "BasicAuthForRealm") {
		op.responses = append(op.responses, payload{code: "401", source: f.pos(site)})
		op.headers["WWW-Authenticate"] = "string"
		return
	}
	if _, ok := f.invoke(site, v, nil, op); !ok && len(auth) == 0 {
		f.warn("MIDDLEWARE", site, "middleware behavior unresolved for "+op.path)
	}
}

// Only infer a bearer challenge when a negative prefix test on the actual
// Authorization header dominates the rejecting return.
func (f *frame) rejectedAuth(cond ast.Expr, code string) {
	if code != "401" && code != "403" {
		return
	}
	neg, ok := cond.(*ast.UnaryExpr)
	if !ok || neg.Op != token.NOT {
		return
	}
	c, ok := neg.X.(*ast.CallExpr)
	if !ok || len(c.Args) != 2 {
		return
	}
	info := f.pkg.TypesInfo
	if ident(symbol(info, c.Fun)) != (Selector{"strings", "", "HasPrefix"}) || literal(info, c.Args[1]) != "Bearer " {
		return
	}
	get, ok := c.Args[0].(*ast.CallExpr)
	if !ok || len(get.Args) != 1 || !strings.EqualFold(literal(info, get.Args[0]), "Authorization") {
		return
	}
	switch ident(symbol(info, get.Fun)) {
	case Selector{gin, "Context", "GetHeader"}, Selector{"net/http", "Header", "Get"}:
		f.require(f.op, []Requirement{{{ID: "Bearer", Definition: Object{"type": "http", "scheme": "bearer"}}}}, c)
	}
}

func (f *frame) ginMiddleware(c *ast.CallExpr, fn *types.Func, base value, args []value) (value, bool) {
	switch fn.Name() {
	case "BasicAuth", "BasicAuthForRealm":
		return value{fn: fn, auth: []Requirement{{{ID: "Basic", Definition: Object{"type": "http", "scheme": "basic"}}}}}, true
	case "Use":
		if s, ok := c.Fun.(*ast.SelectorExpr); ok {
			base.middleware = append(slices.Clone(base.middleware), args...)
			f.bind(s.X, base)
			return base, true
		}
	}
	return value{}, false
}

// Security scheme credentials must not also appear as ordinary parameters.
func (op *route) credential(q param) bool {
	for _, set := range op.auth {
		for _, item := range set {
			def := item.Definition
			switch def["type"] {
			case "apiKey":
				name := str(def["name"])
				if q.in == def["in"] && (q.name == name || q.in == "header" && strings.EqualFold(q.name, name)) {
					return true
				}
			case "http", "oauth2", "openIdConnect":
				if q.in == "header" && strings.EqualFold(q.name, "Authorization") {
					return true
				}
			}
		}
	}
	return false
}
