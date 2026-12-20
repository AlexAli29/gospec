package gospec

import (
	"go/types"
	"reflect"
	"slices"
	"strings"
	"unicode"
)

type candidate struct {
	v                                                *types.Var
	tag                                              reflect.StructTag
	name                                             string
	depth                                            int
	tagged, optional, empty, zero, quoted, formatted bool
}

func validTag(name string) bool {
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("!#$%&()*+-./:;<=>?@[]^_{|}~ ", r) {
			return false
		}
	}
	return name != ""
}
func deref(t types.Type) (types.Type, bool) {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		return types.Unalias(p.Elem()), true
	}
	return t, false
}

// Select names before applying policy. Ambiguous promoted fields disappear.
func fields(s *types.Struct) []candidate {
	groups := map[string][]candidate{}
	active := map[*types.Struct]bool{}
	var visit func(*types.Struct, int, bool)
	visit = func(st *types.Struct, depth int, optional bool) {
		if active[st] {
			return
		}
		active[st] = true
		defer delete(active, st)
		for i := 0; i < st.NumFields(); i++ {
			v := st.Field(i)
			tag := reflect.StructTag(st.Tag(i))
			raw := tag.Get("json")
			if raw == "-" {
				continue
			}
			name, flags, tagged := parseFieldTag(raw)
			t, pointer := deref(v.Type())
			nested, isStruct := t.Underlying().(*types.Struct)
			if !v.Exported() && !(v.Embedded() && isStruct) {
				continue
			}
			if !tagged {
				if v.Embedded() && isStruct {
					visit(nested, depth+1, optional || pointer)
					continue
				}
				name = v.Name()
			}
			groups[name] = append(groups[name], candidate{v, tag, name, depth, tagged, optional, slices.Contains(flags, "omitempty"), slices.Contains(flags, "omitzero"), slices.Contains(flags, "string"), jsonV2 && slices.Contains(flags, "format")})
		}
	}
	visit(s, 0, false)
	var out []candidate
	for _, group := range groups {
		best := group[0]
		ambiguous := false
		for _, c := range group[1:] {
			if c.depth < best.depth || c.depth == best.depth && c.tagged && !best.tagged {
				best = c
				ambiguous = false
			} else if c.depth == best.depth && c.tagged == best.tagged {
				ambiguous = true
			}
		}
		if !ambiguous {
			out = append(out, best)
		}
	}
	slices.SortFunc(out, func(a, b candidate) int { return strings.Compare(a.name, b.name) })
	return out
}

// The v2 implementation also backs encoding/json on newer toolchains. Its
// member grammar accepts non-identifier names and parses options separately.
func parseFieldTag(raw string) (string, []string, bool) {
	name, options, _ := strings.Cut(raw, ",")
	if !jsonV2 {
		return name, strings.Split(options, ","), validTag(name)
	}
	identifier := func(s string) string {
		for i, r := range s {
			if r != '_' && !unicode.IsLetter(r) && (i == 0 || !unicode.IsNumber(r)) {
				return s[:i]
			}
		}
		return s
	}
	if strings.ContainsAny(name, "\\'\"\x60") {
		original := name
		name = identifier(name)
		if name != "" {
			options = original[len(name):] + "," + options
		}
	}
	var flags []string
	for options != "" {
		part := identifier(options)
		if part == "" {
			_, options, _ = strings.Cut(options, ",")
			continue
		}
		options = options[len(part):]
		recognized := part != "format"
		if (part == "case" || part == "format") && strings.HasPrefix(options, ":") {
			options = options[1:]
			if part == "format" && strings.HasPrefix(options, "'") {
				for i := 1; i < len(options); i++ {
					if options[i] == '\\' {
						i++
						continue
					}
					if options[i] == '\'' {
						recognized = i > 1
						options = options[i+1:]
						break
					}
				}
			} else {
				value := identifier(options)
				recognized = value != ""
				options = options[len(value):]
			}
		}
		options = strings.TrimPrefix(options, ",")
		if recognized {
			flags = append(flags, part)
		}
	}
	return string([]rune(name)), flags, name != ""
}
