package gospec

import (
	"fmt"
	"go/ast"
	"go/types"
	"mime"
	"slices"
	"strings"
)

// Selector matches a declaration, including unexported names, by Go identity.
type Selector struct{ Package, Receiver, Name string }
type Action string

const (
	Register  Action = "register"
	Group     Action = "group"
	Bind      Action = "bind"
	Getter    Action = "getter"
	Respond   Action = "respond"
	Wrap      Action = "wrap"
	Authorize Action = "authorize"
)

// Adapter indexes explicit arguments from zero, excluding the receiver.
// Handler -1 means the last expanded variadic argument.
type Adapter struct {
	MethodArg                 *int
	Security                  []Requirement
	Symbol                    Selector
	Action                    Action
	Method, Media, In, Status string
	Path, Handler, Body, Code int
}

// Argument selects a zero-based argument position, including position zero.
func Argument(i int) *int { return &i }

// WithoutAdapters bypasses matching symbol adapters while retaining ordinary
// Go traversal. Use it to test the behavior of a wrapper without registration hints.
func (b *Builder) WithoutAdapters(selectors ...Selector) *Builder {
	b.disabled = append(b.disabled, selectors...)
	return b
}
func (b *Builder) Adapters(a ...Adapter) *Builder { b.adapters = append(b.adapters, a...); return b }
func (a Adapter) validate() error {
	if a.Symbol.Package == "" || a.Symbol.Name == "" || a.Path < 0 || a.Handler < -1 || a.Body < 0 || a.Code < 0 {
		return fmt.Errorf("invalid adapter for %+v", a.Symbol)
	}
	if a.Media != "" {
		media, _, err := mime.ParseMediaType(a.Media)
		if err != nil || !strings.Contains(media, "/") {
			return fmt.Errorf("invalid media type for %+v", a.Symbol)
		}
	}
	if a.Status != "" && !statusPattern.MatchString(a.Status) {
		return fmt.Errorf("invalid fixed status for %+v", a.Symbol)
	}
	switch a.Action {
	case Register:
		if a.MethodArg == nil && !isMethod(a.Method) || a.MethodArg != nil && (*a.MethodArg < 0 || a.Method != "") {
			return fmt.Errorf("invalid HTTP method %s", a.Method)
		}
	case Authorize:
		if len(a.Security) == 0 {
			return fmt.Errorf("authorization requires explicit alternatives")
		}
		for _, set := range a.Security {
			for _, cred := range set {
				if cred.ID == "" || !validScheme(cred.Definition, false) {
					return fmt.Errorf("invalid security scheme %q", cred.ID)
				}
			}
		}
	case Respond, Bind, Wrap, Group:
	case Getter:
		if !slices.Contains([]string{"query", "header", "cookie", "path"}, a.In) {
			return fmt.Errorf("invalid parameter location")
		}
	default:
		return fmt.Errorf("unknown action %q", a.Action)
	}
	return nil
}

func (a Adapter) fits(n int) bool {
	handler := n > 0 && a.Handler < n
	switch a.Action {
	case Register:
		return handler && a.Path < n && (a.MethodArg == nil || *a.MethodArg < n)
	case Getter, Group:
		return a.Path < n
	case Wrap:
		return handler
	case Bind:
		return a.Body < n
	case Respond:
		return (a.Status != "" || a.Code < n) && (a.Body < n || a.Status == "204" || a.Status == "304")
	default:
		return true
	}
}
func isMethod(s string) bool {
	return slices.Contains([]string{"GET", "POST", "PATCH", "PUT", "DELETE", "HEAD", "OPTIONS", "TRACE"}, s)
}
func ident(fn *types.Func) Selector {
	if fn == nil || fn.Pkg() == nil {
		return Selector{}
	}
	s := Selector{Package: fn.Pkg().Path(), Name: fn.Name()}
	if r := fn.Signature().Recv(); r != nil {
		s.Receiver = receiver(r.Type())
	}
	return s
}
func builtin(s Selector) (Adapter, bool) {
	a := Adapter{Symbol: s, Handler: -1, Media: jsonMedia}
	name := s.Name
	switch s.Package {
	case gin, "github.com/labstack/echo/v4", "github.com/labstack/echo/v5", "github.com/gofiber/fiber/v2", "github.com/gofiber/fiber/v3", "github.com/go-chi/chi/v5", "github.com/julienschmidt/httprouter":
		if isMethod(strings.ToUpper(name)) && s.Receiver != "Context" && s.Receiver != "Ctx" {
			a.Action = Register
			a.Method = strings.ToUpper(name)
			if strings.Contains(s.Package, "labstack") {
				a.Handler = 1
			}
		} else {
			switch name {
			case "Group", "With":
				a.Action = Group
			case "ShouldBindJSON", "BindJSON", "BodyParser", "Bind", "Body":
				a.Action = Bind
			case "ShouldBindXML", "BindXML":
				a.Action = Bind
				a.Media = "application/xml"
			case "Query", "QueryParam", "DefaultQuery", "GetQuery":
				a.Action = Getter
				a.In = "query"
			case "Cookie", "Cookies":
				a.Action = Getter
				a.In = "cookie"
			case "GetHeader":
				a.Action = Getter
				a.In = "header"
			case "JSON", "IndentedJSON", "PureJSON", "AbortWithStatusJSON", "XML", "String", "NoContent", "SendStatus", "Status", "AbortWithStatus", "Redirect":
				a.Action = Respond
				a.Body = 1
				if name == "XML" {
					a.Media = "application/xml"
				}
				if name == "String" {
					a.Media = "text/plain"
				}
				if strings.Contains(s.Package, "gofiber") && name == "JSON" {
					a.Status = "200"
					a.Body = 0
				}
			}
		}
	case "net/http":
		switch name {
		case "Handle", "HandleFunc":
			if s.Receiver == "" || s.Receiver == "ServeMux" {
				a.Action = Register
			}
		case "Error":
			a.Action = Respond
			a.Body = 1
			a.Code = 2
			a.Media = "text/plain"
		case "Cookie":
			a.Action = Getter
			a.In = "cookie"
		case "Get":
			if s.Receiver == "Header" {
				a.Action = Getter
				a.In = "header"
			}
		case "FormValue":
			a.Action = Getter
			a.In = "query"
		}
	case "net/url":
		if s.Receiver == "Values" && name == "Get" {
			a.Action = Getter
			a.In = "query"
		}
	case "encoding/json", "encoding/xml":
		if s.Package == "encoding/xml" {
			a.Media = "application/xml"
		}
		switch name {
		case "Decode":
			if s.Receiver == "Decoder" {
				a.Action = Bind
			}
		case "Encode":
			if s.Receiver == "Encoder" {
				a.Action = Respond
				a.Status = "200"
			}
		}
	}
	return a, a.Action != ""
}
func (f *frame) httpCall(c *ast.CallExpr, fn value, args []value) (value, bool) {
	s := ident(fn.fn)
	if slices.Contains(f.config.disabled, s) {
		return value{}, false
	}
	if fn.fn != nil {
		f.gatewayCall(fn.fn, args)
		if f.generatedCall(fn.fn) {
			return value{}, true
		}
		if handler, ok := f.ogen[fn.fn.Pkg()]; ok && s.Name == "NewServer" {
			f.ogenRoutes(handler)
			return value{}, true
		}
	}
	if s.Package == "go.uber.org/fx" {
		return f.fxCall(c, s.Name, args)
	}
	if s.Name == "" {
		return value{}, false
	}
	if s.Package == "net/url" && s.Receiver == "URL" && s.Name == "Query" {
		return value{query: true}, true
	}
	if f.op != nil && s.Name == "Decode" && s.Receiver == "Decoder" && len(args) == 2 && args[1].query {
		switch s.Package {
		case "github.com/gorilla/schema":
			f.addParameters(c, args[0].typ, "schema", "query")
			return value{}, true
		case "github.com/go-playground/form/v4":
			f.addParameters(c, args[0].typ, "form", "query")
			return value{}, true
		}
	}
	if s.Package == gin && f.op != nil && len(args) == 1 {
		switch s.Name {
		case "ShouldBindQuery", "BindQuery":
			f.addParameters(c, args[0].typ, "form", "query")
			return value{}, true
		case "ShouldBindHeader", "BindHeader":
			f.addParameters(c, args[0].typ, "header", "header")
			return value{}, true
		}
	}
	if v, ok := f.codec(c, s, args); ok {
		return v, true
	}
	base := value{}
	if fn.recv != nil {
		base = *fn.recv
	}
	if v, ok := f.representation(c, s, base, args); ok {
		return v, true
	}
	if s.Package == gin {
		if result, ok := f.ginMiddleware(c, fn.fn, base, args); ok {
			return result, true
		}
	}
	if s.Package == humaPkg && s.Name == "Register" {
		f.huma(c, args)
		return value{}, true
	}
	if s.Package == "github.com/oapi-codegen/runtime" && strings.HasPrefix(s.Name, "BindQueryParameter") && f.op != nil && len(args) > 3 {
		f.op.params = append(f.op.params, param{name: args[3].text, in: "query", required: args[2].text == "true"})
		return value{}, true
	}
	if s.Package == chiPkg && s.Name == "Group" && len(args) == 1 {
		f.invoke(c, args[0], []value{base}, f.op)
		return base, true
	}
	if s.Package == "net/http" && s.Name == "ServeHTTP" && base.closure != nil {
		return f.invoke(c, base, args, f.op)
	}
	if v, ok := f.transportCall(c, s, base, args); ok {
		return v, true
	}
	if v, ok := f.routerCall(c, s, base, args); ok {
		return v, true
	}
	get := func(i int) value {
		if i < 0 {
			i = len(args) - 1
		}
		if i < 0 || i >= len(args) {
			return value{}
		}
		return args[i]
	}
	if s.Package == "net/http" {
		switch s.Name {
		case "NewServeMux":
			return value{mux: new([]*route)}, true
		case "StripPrefix":
			inner := get(1)
			inner.strip = get(0).text
			return inner, true
		}
	}
	if f.op != nil && s.Package == "net/http" && s.Receiver == "ResponseWriter" {
		switch s.Name {
		case "WriteHeader":
			if f.code == "" && !f.committed {
				code := f.resolveStatus(c, get(0).text)
				// Informational responses keep the final response open, except 101.
				if !strings.HasPrefix(code, "1") || code == "101" {
					f.code = code
				}
			}
			return base, true
		case "Write":
			if data := get(0).encoded; data != nil {
				n := len(f.op.responses)
				f.emit(c, f.code, data.media, data.typ, data.literal)
				if len(f.op.responses) > n {
					f.op.responses[n].codec = data.codec
				}
			} else {
				f.emit(c, f.code, "application/octet-stream", get(0).typ, nil)
			}
			return base, true
		}
	}
	if s.Package == gin && s.Name == "Header" && f.op != nil {
		f.op.headers[get(0).text] = "string"
		return base, true
	}
	if s.Package == "github.com/go-chi/chi/v5" && s.Name == "Route" {
		base.text += get(0).text
		f.invoke(c, get(1), []value{base}, f.op)
		return base, true
	}
	if f.op != nil && s.Name == "Status" && strings.Contains(s.Package, "gofiber/") {
		f.code = f.resolveStatus(c, get(0).text)
		return base, true
	}
	if s.Package == "github.com/gorilla/mux" && s.Name == "HandleFunc" {
		return value{text: get(0).text, list: args}, true
	}
	a, ok := builtin(s)
	if !ok {
		a, args, ok = nativeCall(s, args)
	}
	if s.Package == "github.com/gorilla/mux" && s.Name == "Methods" {
		a = Adapter{Action: Register, Method: get(0).text, Handler: 1}
		args = base.list
		base = value{}
		ok = true
	}
	if s.Package == "net/http" && s.Receiver == "Header" && s.Name == "Set" && f.op != nil {
		if name := get(0).text; name != "" && !strings.EqualFold(name, "Content-Type") {
			f.op.headers[name] = "string"
		}
		return value{}, true
	}
	for _, custom := range f.config.adapters {
		if custom.Symbol == s {
			if !custom.fits(len(args)) {
				f.warn("ADAPTER", c, fmt.Sprintf("argument index out of bounds for %s with %d arguments", s.Name, len(args)))
				return value{}, true
			}
			a = custom
			ok = true
		}
	}
	if !ok {
		return value{}, false
	}
	switch a.Action {
	case Group:
		base.text += get(a.Path).text
		if len(args) > 1 {
			base.middleware = append(slices.Clone(base.middleware), args[1:]...)
		}
		return base, true
	case Register:
		if f.op != nil {
			return value{}, true
		}
		method, path := a.Method, get(a.Path).text
		if a.MethodArg != nil {
			method = get(*a.MethodArg).text
		}
		if s.Package == "net/http" {
			if m, p, found := strings.Cut(path, " "); found {
				method, path = m, p
				if strings.HasSuffix(path, "/{$}") {
					path = strings.TrimSuffix(path, "{$}")
				}
			}
		}
		h := get(a.Handler)
		if h.mux != nil && h.strip != "" && strings.TrimSuffix(path, "/") == strings.TrimSuffix(h.strip, "/") {
			for _, r := range *h.mux {
				r.path = joinPath(h.strip, r.path)
				if base.mux != nil {
					*base.mux = append(*base.mux, r)
				}
			}
			return value{}, true
		}
		if h.mux != nil && len(*h.mux) > 0 && method == "" && strings.HasSuffix(path, "/") {
			for _, child := range *h.mux {
				if !strings.HasPrefix(child.path, path) {
					f.warn("MOUNT", c, "child route outside mounted path "+path)
				}
			}
			return value{}, true
		}
		if method == "" && strings.HasPrefix(path, "/") && f.dispatchHandler(c, h, path) {
			return value{}, true
		}
		if !isMethod(method) || path == "" {
			f.warn("DYNAMIC_ROUTE", c, "method or path unresolved; supply a registration rule or runtime inventory")
			return value{}, true
		}
		path = joinPath(base.text, path)
		host := ""
		if !strings.HasPrefix(path, "/") {
			hostname, relative, ok := strings.Cut(path, "/")
			// A registered HTTP target needs both a literal authority and a handler.
			if s.Package != "net/http" || !ok || strings.ContainsAny(hostname, "?#@{} %\\") || h.typ == nil || h.typ == types.Typ[types.UntypedNil] {
				f.warn("HOST", c, "unresolved host or handler in host-qualified registration")
				return value{}, true
			}
			host = hostname
			path = "/" + relative
		}
		if h.fn == nil && h.body == nil && h.typ != nil {
			if method, _, _ := types.LookupFieldOrMethod(h.typ, false, nil, "ServeHTTP"); method != nil {
				if handler, ok := method.(*types.Func); ok {
					v := h
					h.fn = handler.Origin()
					h.recv = &v
				}
			}
		}
		op := &route{host: host, method: method, path: path, source: f.pos(c), headers: map[string]string{}, middleware: base.middleware}
		if a.Handler == -1 && len(args) > 2 {
			op.middleware = append(slices.Clone(base.middleware), args[1:len(args)-1]...)
		}
		for _, m := range op.middleware {
			f.middleware(c, m, op)
		}
		if handler, ok := f.funcs[h.fn]; ok {
			op.doc = strings.TrimSpace(handler.decl.Doc.Text())
		}
		if _, ok := f.invoke(c, h, nil, op); !ok {
			f.warn("HANDLER", c, "cannot resolve handler for "+path)
		}
		if len(op.responses) == 0 && f.lastStatus != "" {
			op.responses = append(op.responses, payload{code: f.lastStatus, source: f.pos(c)})
		}
		f.lastStatus = ""
		if base.mux != nil {
			*base.mux = append(*base.mux, op)
		}
		f.routes = append(f.routes, op)
	case Wrap:
		return get(a.Handler), true
	case Authorize:
		if f.op != nil {
			f.require(f.op, a.Security, c)
			return value{}, true
		}
		fn.auth = a.Security
		return fn, true
	case Bind:
		if f.op != nil && len(args) > a.Body {
			f.addBody(payload{media: a.Media, typ: get(a.Body).typ, source: f.pos(c)})
			if a.Body < len(c.Args) {
				if ptr, ok := c.Args[a.Body].(*ast.UnaryExpr); ok {
					if id, ok := ptr.X.(*ast.Ident); ok {
						f.op.request.target = f.pkg.TypesInfo.ObjectOf(id)
					}
				}
			}
		}
	case Getter:
		if f.op != nil && get(a.Path).text != "" {
			f.op.params = append(f.op.params, param{name: get(a.Path).text, in: a.In})
		}
	case Respond:
		if f.op != nil {
			code := a.Status
			if f.code != "" && (code != "" || s.Package == "net/http") {
				code = f.code
			} else if code == "" {
				code = f.resolveStatus(c, get(a.Code).text)
			}
			t := get(a.Body).typ
			if s.Name == "Redirect" || code == "204" || code == "304" {
				t = nil
			}
			f.emit(c, code, a.Media, t, get(a.Body).fields)
		}
	}
	return value{}, true
}
func joinPath(prefix, path string) string {
	if prefix == "" {
		return path
	}
	return strings.TrimSuffix(prefix, "/") + "/" + strings.TrimPrefix(path, "/")
}
func (f *frame) resolveStatus(c *ast.CallExpr, code string) string {
	if code == "" {
		f.warn("STATUS", c, "dynamic HTTP status, using the default response")
		return "default"
	}
	return code
}

func (f *frame) emit(c *ast.CallExpr, code, media string, t types.Type, fields map[string]value) {
	if f.committed {
		return
	}
	if code == "" {
		if t == nil {
			f.warn("STATUS", c, "status not resolved")
			return
		}
		code = "200"
	}
	if f.media != "" {
		media = f.media
	}
	if code == "204" || code == "304" {
		t = nil
	}
	if media == "" {
		media = jsonMedia
	}
	f.op.responses = append(f.op.responses, payload{literal: fields, code: code, media: media, typ: t, source: f.pos(c)})
	f.committed = true
}
