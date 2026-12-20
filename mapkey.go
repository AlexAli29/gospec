package gospec

import (
	"encoding/json"
	"go/types"
	"strings"
)

// Object property names are always JSON strings. Restrict integer keys to
// their lexical domain. The exact width still depends on the Go key type.
func (d *renderer) mapSchema(t *types.Map, input bool, owner string) Object {
	obj := Object{"type": "object", "additionalProperties": d.schema(t.Elem(), input, false, owner)}
	key := t.Key()
	if basic, ok := key.Underlying().(*types.Basic); ok {
		switch {
		case basic.Info()&types.IsString != 0:
			return obj
		case basic.Info()&types.IsInteger != 0:
			digits := "(?:0|[1-9][0-9]*)"
			if input {
				digits = "[0-9]+"
			}
			if basic.Info()&types.IsUnsigned == 0 {
				if input {
					digits = "[+-]?" + digits
				} else {
					digits = "(?:0|-?[1-9][0-9]*)"
				}
			}
			obj["propertyNames"] = Object{"type": "string", "pattern": "^" + digits + "$"}
			return obj
		}
	}
	if named, ok := types.Unalias(key).(*types.Named); ok {
		switch d.typeKey(named) {
		case "github.com/google/uuid.UUID", "github.com/gofrs/uuid/v5.UUID":
			obj["propertyNames"] = Object{"type": "string", "format": "uuid"}
			return obj
		case "net/netip.Addr", "net/netip.AddrPort", "net/netip.Prefix":
			return obj
		}
	}
	d.issues = append(d.issues, diagnostic("MAP_KEY", d.current.source, "unresolved JSON key encoding for "+key.String(), d.operation))
	return obj
}

// A quoted oneof value can contain spaces. Numeric choices must stay numbers
// in the document, including integers that cannot round-trip through float64.
func choices(raw string, typ any) ([]any, bool) {
	var values []any
	for raw = strings.TrimSpace(raw); raw != ""; raw = strings.TrimSpace(raw) {
		var value string
		if raw[0] == '\'' {
			end := strings.IndexByte(raw[1:], '\'')
			if end < 0 {
				return nil, false
			}
			value, raw = raw[1:end+1], raw[end+2:]
			if len(raw) > 0 && raw[0] != ' ' {
				return nil, false
			}
		} else {
			value, raw, _ = strings.Cut(raw, " ")
		}
		switch typ {
		case "string":
			values = append(values, value)
		case "integer", "number":
			if value == "" || !strings.ContainsRune("0123456789-", rune(value[0])) || !json.Valid([]byte(value)) || typ == "integer" && strings.ContainsAny(value, "eE.") {
				return nil, false
			}
			values = append(values, json.Number(value))
		default:
			return nil, false
		}
	}
	return values, len(values) > 0
}
