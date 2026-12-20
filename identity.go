package gospec

import (
	"fmt"
	"go/types"
	"strings"
)

// Identity reserves a published component name for all historical selectors
// of one DTO. Simultaneous declarations of the same identity are ambiguous.
type Identity struct {
	ID, Name string
	Symbols  []Selector
}

type NamingStrategy string

const (
	ShortNames     NamingStrategy = "short"
	QualifiedNames NamingStrategy = "qualified-hash"
)

func (b *Builder) Naming(strategy NamingStrategy) *Builder { b.naming = strategy; return b }
func (b *Builder) Identities(ids ...Identity) *Builder {
	b.identities = append(b.identities, ids...)
	return b
}
func (b *Builder) identityRules() (map[string]Identity, error) {
	if b.naming != "" && b.naming != ShortNames && b.naming != QualifiedNames {
		return nil, fmt.Errorf("unknown naming strategy %q", b.naming)
	}
	result := map[string]Identity{}
	ids := map[string]bool{}
	names := map[string]bool{}
	for _, entry := range b.identities {
		name := strings.ToLower(sanitize(entry.Name))
		if entry.ID == "" || entry.Name == "" || len(entry.Symbols) == 0 || ids[entry.ID] || names[name] {
			return nil, fmt.Errorf("empty or duplicate stable identity %q", entry.ID)
		}
		names[name] = true
		ids[entry.ID] = true
		for _, sel := range entry.Symbols {
			key := sel.Package + "." + sel.Name
			if sel.Receiver != "" || sel.Package == "" || sel.Name == "" || result[key].ID != "" || b.aliases[key] != "" {
				return nil, fmt.Errorf("ambiguous identity selector %s", key)
			}
			result[key] = entry
		}
	}
	return result, nil
}
func (p *program) typeKey(n *types.Named) string {
	k := types.TypeString(n, nil)
	obj := n.Obj()
	if obj.Pkg() == nil || obj.Parent() == nil || obj.Parent() == obj.Pkg().Scope() {
		return k
	}
	// A function-local type does not share identity with a package type or with
	// the identically named local type of another function.
	for fn, f := range p.funcs {
		if fn.Pkg() == obj.Pkg() && f.decl.Pos() < obj.Pos() && obj.Pos() < f.decl.End() {
			return k + "@" + fn.FullName() + "/" + fmt.Sprint(obj.Pos()-f.decl.Pos())
		}
	}
	return k + "@" + p.location(obj.Pos())
}
