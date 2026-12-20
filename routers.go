package gospec

import (
	"go/ast"
	"regexp"
	"slices"
	"strings"
)

const (
	chiPkg     = "github.com/go-chi/chi/v5"
	kratosPkg  = "github.com/go-kratos/kratos/v3/transport/http"
	restfulPkg = "github.com/emicklei/go-restful/v3"
	fastPkg    = "github.com/valyala/fasthttp"
)

var angleParam = regexp.MustCompile(`<([a-zA-Z0-9_]+)>`)

// routePattern is a value returned by a pattern constructor or a fluent
// builder. Creating the value alone is not a route registration.
type routePattern struct {
	method, path string
	handler      *value
}

func directRouter(s Selector) bool {
	switch s.Package {
	case "github.com/uptrace/bunrouter":
		return slices.Contains([]string{"Group", "CompatGroup", "VerboseGroup"}, s.Receiver)
	case "github.com/go-ozzo/ozzo-routing/v2":
		return s.Receiver == "RouteGroup"
	case "github.com/beego/beego/v2/server/web":
		return s.Receiver == "ControllerRegister" || s.Receiver == "HttpServer" || s.Receiver == ""
	case "github.com/kataras/iris/v12/core/router":
		return s.Receiver == "APIBuilder" || s.Receiver == "Party"
	case "github.com/gobuffalo/buffalo":
		return s.Receiver == "App"
	case "github.com/fasthttp/router":
		return s.Receiver == "Router" || s.Receiver == "Group"
	case kratosPkg:
		return s.Receiver == "Router"
	}
	return false
}

func (f *frame) routerCall(c *ast.CallExpr, s Selector, base value, args []value) (value, bool) {
	if s.Package == chiPkg && s.Name == "NewRouter" {
		return value{mux: new([]*route)}, true
	}
	if s.Package == kratosPkg {
		if s.Name == "Vars" {
			return value{pathValues: true}, true
		}
		if s.Name == "Route" && len(args) > 0 {
			return value{text: args[0].text}, true
		}
	}
	if s.Package == "net/url" && base.pathValues && s.Name == "Get" {
		return value{}, true
	}
	if len(args) == 0 {
		return value{}, false
	}
	if s.Package == "goji.io/pat" && isMethod(strings.ToUpper(s.Name)) {
		return value{pattern: &routePattern{method: strings.ToUpper(s.Name), path: args[0].text}}, true
	}
	if s.Package == restfulPkg {
		switch {
		case s.Receiver == "WebService" && s.Name == "Path":
			base.text = args[0].text
			if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
				f.bind(sel.X, base)
			}
			return base, true
		case s.Receiver == "WebService" && isMethod(s.Name):
			return value{pattern: &routePattern{method: s.Name, path: args[0].text}}, true
		case s.Receiver == "RouteBuilder" && s.Name == "To" && base.pattern != nil:
			base.pattern.handler = &args[0]
			return base, true
		case s.Receiver == "RouteBuilder" && base.pattern != nil:
			return base, true
		case s.Name == "AddHeader" && f.op != nil:
			f.op.headers[args[0].text] = "string"
			return value{}, true
		}
	}
	return value{}, false
}

func nativeCall(s Selector, args []value) (Adapter, []value, bool) {
	a := Adapter{Symbol: s, Handler: -1, Media: jsonMedia}
	switch {
	case directRouter(s) && isMethod(strings.ToUpper(s.Name)):
		a.Action = Register
		a.Method = strings.ToUpper(s.Name)
		if s.Package == kratosPkg {
			a.Handler = 1
		}
		if s.Package == "github.com/go-ozzo/ozzo-routing/v2" && len(args) > 0 {
			args[0].text = angleParam.ReplaceAllString(args[0].text, "{$1}")
		}
	case s.Package == "goji.io" && s.Receiver == "Mux" && (s.Name == "HandleFunc" || s.Name == "Handle") && len(args) > 0:
		a.Action = Register
		if pat := args[0].pattern; pat != nil {
			a.Method = pat.method
			args[0].text = pat.path
		}
	case s.Package == restfulPkg:
		switch s.Name {
		case "Route":
			a.Action = Register
			if len(args) > 0 && args[0].pattern != nil && args[0].pattern.handler != nil {
				pat := args[0].pattern
				a.Method = pat.method
				args = []value{{text: pat.path}, *pat.handler}
			}
		case "ReadEntity":
			a.Action = Bind
		case "QueryParameter":
			a.Action = Getter
			a.In = "query"
		case "WriteHeaderAndEntity", "WriteHeader":
			a.Action = Respond
			a.Body = 1
		case "WriteEntity":
			a.Action = Respond
			a.Status = "200"
		}
	case (s.Package == "github.com/fasthttp/router" || s.Package == "github.com/zeromicro/go-zero/rest/httpx") && s.Name == "Handle" && len(args) == 3:
		a.Action = Register
		a.Method = args[0].text
		a.Path = 1
		a.Handler = 2
	}
	return a, args, a.Action != ""
}
