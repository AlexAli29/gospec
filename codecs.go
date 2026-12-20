package gospec

import (
	"go/ast"
	"go/types"
)

func wireMedia(pkg string) string {
	switch pkg {
	case "encoding/json", "encoding/json/v2", "github.com/json-iterator/go", "github.com/bytedance/sonic", "github.com/goccy/go-json", "github.com/mailru/easyjson", "google.golang.org/protobuf/encoding/protojson":
		return jsonMedia
	case "encoding/xml":
		return "application/xml"
	case "github.com/goccy/go-yaml":
		return "application/yaml"
	case "github.com/vmihailenco/msgpack/v5":
		return "application/msgpack"
	case "google.golang.org/protobuf/proto":
		return "application/protobuf"
	}
	return ""
}
func opaque(media string) bool {
	return media == "application/octet-stream" || media == "application/msgpack" || media == "application/protobuf"
}

// A marshal call is evidence of a response only when the encoded value
// reaches a recognized HTTP writer. Local buffers and discarded results
// must not create a response.
func (f *frame) codec(c *ast.CallExpr, s Selector, args []value) (value, bool) {
	if f.op == nil || len(args) == 0 || s.Receiver != "" {
		return value{}, false
	}
	if s.Package == "io" && s.Name == "ReadAll" && args[0].requestBody {
		return value{list: []value{{requestBody: true, typ: types.NewSlice(types.Typ[types.Byte])}, {}}}, true
	}
	media := wireMedia(s.Package)
	if media == "" {
		return value{}, false
	}
	switch s.Name {
	case "Marshal":
		t := args[0].typ
		if t != nil {
			if _, ok := c.Args[0].(*ast.UnaryExpr); ok {
				t, _ = deref(t)
			}
		}
		data := &payload{typ: t, source: f.pos(c), media: media, codec: s.Package, literal: args[0].fields}
		return value{list: []value{{encoded: data, typ: types.NewSlice(types.Typ[types.Byte])}, {}}}, true
	case "Unmarshal":
		if len(args) > 1 && args[0].requestBody {
			f.addBody(payload{typ: args[1].typ, source: f.pos(c), media: media, codec: s.Package})
		}
		return value{}, true
	}
	return value{}, false
}
