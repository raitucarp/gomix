package alias

import (
	"strings"
)

// ExpandPatterns makes package patterns absolute: a pattern without a dot
// in its first element is relative to the gomix module.
func ExpandPatterns(patterns []string) []string { return expand(patterns) }

func expand(patterns []string) []string {
	var out []string
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		first := strings.SplitN(p, "/", 2)[0]
		if !strings.Contains(first, ".") {
			p = Module + "/" + strings.TrimPrefix(p, "./")
		}
		out = append(out, p)
	}
	return out
}

func excluded(path string, exclude []string) bool {
	for _, e := range exclude {
		if strings.HasSuffix(e, "/...") {
			base := strings.TrimSuffix(e, "/...")
			if path == base || strings.HasPrefix(path, base+"/") {
				return true
			}
		} else if path == e {
			return true
		}
	}
	return false
}

// named reports whether path is listed exactly (not through "/...") in
// patterns: internal packages are aliased only when named like this.
func named(path string, patterns []string) bool {
	for _, p := range patterns {
		if p == path {
			return true
		}
	}
	return false
}
