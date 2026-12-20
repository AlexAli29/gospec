package gospec

import (
	"go/ast"
	"go/types"
	"mime"
	"strings"
)

const multipartMedia = "multipart/form-data"
const formMedia = "application/x-www-form-urlencoded"

func isStream(media string) bool {
	switch media {
	case "text/event-stream", "application/x-ndjson", "application/ndjson", "application/json-seq", "application/stream+json":
		return true
	}
	return false
}
func (f *frame) formField(site ast.Node, name string, file, multiple bool) {
	if name == "" {
		f.warn("PARAMETER", site, "dynamic form field")
		return
	}
	if f.op.form == nil {
		f.op.form = Object{}
	}
	schema := Object{"type": "string"}
	if file {
		schema["format"] = "binary"
		f.op.multipart = true
	}
	if multiple {
		schema = Object{"type": "array", "items": schema}
	}
	f.op.form[name] = schema
}

func (f *frame) index(x *ast.IndexExpr, out *value) {
	if f.op == nil || out.fn != nil {
		return
	}
	info := f.pkg.TypesInfo
	if sel, ok := x.X.(*ast.SelectorExpr); ok && isType(info.TypeOf(sel.X), "mime/multipart.Form") {
		if sel.Sel.Name == "File" || sel.Sel.Name == "Value" {
			f.formField(x, literal(info, x.Index), sel.Sel.Name == "File", true)
		}
		return
	}
	if isType(info.TypeOf(x.X), "net/url.Values") && f.eval(x.X).query {
		name := literal(info, x.Index)
		if name == "" {
			f.warn("PARAMETER", x, "dynamic query name")
			return
		}
		f.op.params = append(f.op.params, param{in: "query", name: name, vector: true})
	}
}

func (f *frame) addBody(body payload) {
	if f.op.request == nil {
		f.op.request = &body
		return
	}
	if f.op.request.media == body.media && types.Identical(f.op.request.typ, body.typ) {
		return
	}
	f.op.otherBodies = append(f.op.otherBodies, *f.op.request)
	f.op.request = &body
}
func (d *renderer) requestBodies(r *route) Object {
	content := Object{}
	if r.request != nil {
		for _, b := range append(r.otherBodies, *r.request) {
			if b.typ == nil {
				continue
			}
			entry := d.content(b, true)
			if prev := object(content[b.media]); prev != nil {
				prev["schema"] = mergeVariants(object(prev["schema"]), object(object(entry[b.media])["schema"]))
			} else {
				content[b.media] = entry[b.media]
			}
		}
	}
	if len(r.form) > 0 {
		media := formMedia
		if r.multipart {
			media = multipartMedia
		}
		content[media] = Object{"schema": Object{"type": "object", "properties": r.form}}
	}
	if len(content) == 0 {
		return nil
	}
	return Object{"required": r.request != nil, "content": content}
}

func (f *frame) representation(c *ast.CallExpr, s Selector, base value, args []value) (value, bool) {
	if f.op == nil {
		return value{}, false
	}
	arg := func(i int) value {
		if i >= len(args) {
			return value{}
		}
		return args[i]
	}
	writer := isType(arg(0).typ, "net/http.ResponseWriter")
	if len(c.Args) > 0 && !writer {
		writer = isType(f.pkg.TypesInfo.TypeOf(c.Args[0]), "net/http.ResponseWriter")
	}
	if !writer && arg(0).typ != nil {
		if pkg := f.pkg.Imports["net/http"]; pkg != nil {
			if obj := pkg.Types.Scope().Lookup("ResponseWriter"); obj != nil {
				if iface, ok := obj.Type().Underlying().(*types.Interface); ok {
					writer = types.Implements(arg(0).typ, iface)
				}
			}
		}
	}
	switch s.Package {
	case "encoding/json", "encoding/xml":
		switch s.Name {
		case "NewEncoder":
			return value{localCodec: !writer && !arg(0).writer}, true
		case "NewDecoder":
			return value{localCodec: !arg(0).requestBody}, true
		case "Encode", "Decode":
			if base.localCodec {
				return value{}, true
			}
		}
	case "net/http":
		switch s.Name {
		case "Header":
			if s.Receiver == "ResponseWriter" {
				return value{writer: true}, true
			}
		case "Set", "Add":
			if s.Receiver != "Header" || !base.writer {
				return value{}, false
			}
			if strings.EqualFold(arg(0).text, "Content-Type") {
				media, _, err := mime.ParseMediaType(arg(1).text)
				if err != nil {
					f.warn("MEDIA", c, "response content type unresolved")
				} else {
					f.media = media
				}
			} else if name := arg(0).text; name != "" {
				f.op.headers[name] = "string"
			}
			return value{}, true
		case "PostFormValue", "FormFile":
			if s.Receiver != "Request" {
				return value{}, false
			}
			f.formField(c, arg(0).text, s.Name == "FormFile", false)
			return value{}, true
		case "ParseMultipartForm":
			f.op.multipart = true
			return value{}, true
		case "SetCookie":
			if writer {
				f.op.headers["Set-Cookie"] = "string"
				return value{}, true
			}
		case "Redirect":
			if writer {
				f.op.headers["Location"] = "string"
				f.emit(c, arg(3).text, "text/html", types.Typ[types.String], nil)
				return value{}, true
			}
		case "ServeContent", "ServeFile", "ServeFileFS":
			if writer {
				media := f.media
				if media == "" {
					media = "application/octet-stream"
					f.warn("MEDIA", c, "content type inferred by net/http at runtime")
				}
				for _, code := range []string{"200", "206", "304", "412", "416"} {
					payload := payload{code: code, source: f.pos(c)}
					if code == "200" || code == "206" {
						payload.typ = types.NewSlice(types.Typ[types.Byte])
						payload.media = media
					}
					if code == "416" {
						payload.typ = types.Typ[types.String]
						payload.media = "text/plain"
					}
					f.op.responses = append(f.op.responses, payload)
				}
				for _, name := range []string{"Range", "If-Range", "If-Match", "If-None-Match", "If-Modified-Since", "If-Unmodified-Since"} {
					f.op.params = append(f.op.params, param{in: "header", name: name})
				}
				f.committed = true
				return value{}, true
			}
		}
	case "io", "fmt":
		if !writer {
			return value{}, false
		}
		switch s.Name {
		case "WriteString", "Fprint", "Fprintln", "Fprintf":
			f.emit(c, f.code, "text/plain", types.Typ[types.String], nil)
			return value{}, true
		case "Copy", "CopyN", "CopyBuffer":
			f.emit(c, f.code, "application/octet-stream", types.NewSlice(types.Typ[types.Byte]), nil)
			return value{}, true
		}
	case gin:
		if s.Receiver != "Context" {
			return value{}, false
		}
		switch s.Name {
		case "PostForm", "GetPostForm", "DefaultPostForm", "PostFormArray", "FormFile":
			f.formField(c, arg(0).text, s.Name == "FormFile", s.Name == "PostFormArray")
			return value{}, true
		case "QueryArray", "GetQueryArray", "QueryMap", "GetQueryMap":
			f.op.params = append(f.op.params, param{name: arg(0).text, in: "query", vector: strings.HasSuffix(s.Name, "Array"), deep: strings.HasSuffix(s.Name, "Map")})
			return value{}, true
		case "SetCookie":
			f.op.headers["Set-Cookie"] = "string"
			return value{}, true
		case "Data":
			media, _, err := mime.ParseMediaType(arg(1).text)
			if err != nil {
				f.warn("MEDIA", c, "invalid Gin data media")
				return value{}, true
			}
			f.emit(c, arg(0).text, media, arg(2).typ, nil)
			return value{}, true
		case "SSEvent":
			f.emit(c, "200", "text/event-stream", types.Typ[types.String], nil)
			return value{}, true
		case "File", "FileAttachment":
			f.emit(c, "200", "application/octet-stream", types.NewSlice(types.Typ[types.Byte]), nil)
			return value{}, true
		}
	}
	return value{}, false
}
