package gospec

import "strings"

type pathMetadata struct {
	path, id    string
	constraints map[string]string
	wildcards   map[string]bool
}

// Resolve potential SDK name collisions independently of registration order.
// Exact method/path duplicates still fail during insertion into the document.
func indexPaths(routes []*route) map[*route]pathMetadata {
	results := make(map[*route]pathMetadata, len(routes))
	counts := map[string]int{}
	for _, r := range routes {
		segments := strings.Split(r.path, "/")
		id := strings.ToLower(r.method)
		constraints := map[string]string{}
		wildcards := map[string]bool{}
		for i, s := range segments {
			if s == "" {
				continue
			}
			if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
				name, pattern, _ := strings.Cut(s[1:len(s)-1], ":")
				s = strings.TrimSuffix(name, "...")
				if s != name {
					wildcards[s] = true
				}
				if pattern != "" {
					constraints[s] = pattern
				}
				segments[i] = "{" + s + "}"
				r.params = append(r.params, param{name: s, in: "path"})
			} else if s[0] == ':' || s[0] == '*' {
				isWildcard := s[0] == '*'
				s = s[1:]
				if isWildcard {
					if s == "" {
						s = "wildcard"
					}
					wildcards[s] = true
				}
				segments[i] = "{" + s + "}"
				r.params = append(r.params, param{name: s, in: "path"})
			}
			s = sanitize(s)
			id += strings.ToUpper(s[:1]) + s[1:]
		}

		counts[strings.ToLower(id)]++
		results[r] = pathMetadata{strings.Join(segments, "/"), id, constraints, wildcards}
	}
	for r, meta := range results {
		if counts[strings.ToLower(meta.id)] > 1 {
			meta.id += "_" + suffix(r.method+" "+meta.path)
			results[r] = meta
		}
	}
	return results
}
