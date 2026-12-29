package alias

import (
	"strings"
	"unicode"
)

// words splits a CamelCase identifier into words; digits stay with the
// word before them: "FaBrand500px" -> Fa, Brand500px.
func words(s string) []string {
	var out []string
	start := 0
	rs := []rune(s)
	for i := 1; i < len(rs); i++ {
		if unicode.IsUpper(rs[i]) && (unicode.IsLower(rs[i-1]) || unicode.IsDigit(rs[i-1]) ||
			(i+1 < len(rs) && unicode.IsLower(rs[i+1]))) {
			out = append(out, string(rs[start:i]))
			start = i
		}
	}
	return append(out, string(rs[start:]))
}

// joinPrefix prefixes name unless it already contains the prefix as whole
// words, and merges an overlapping word: GoogleFont + FontAbel ->
// GoogleFontAbel, Htmx + Addon -> HtmxAddon, Alpine + Alpine -> Alpine.
func joinPrefix(prefix, name string) string {
	pw, nw := words(prefix), words(name)
	for i := 0; i+len(pw) <= len(nw); i++ {
		if strings.Join(nw[i:i+len(pw)], "") == prefix {
			return name
		}
	}
	for k := min(len(pw), len(nw)-1); k > 0; k-- {
		if strings.Join(pw[len(pw)-k:], "") == strings.Join(nw[:k], "") {
			return prefix + strings.Join(nw[k:], "")
		}
	}
	return prefix + name
}

// camel turns "data_display", "modern-normalize" or "components/layout"
// into "DataDisplay", "ModernNormalize", "ComponentsLayout".
func camel(s string) string {
	var b strings.Builder
	upper := true
	for _, r := range s {
		if r == '_' || r == '-' || r == '/' || r == '.' {
			upper = true
			continue
		}
		if upper {
			b.WriteRune(unicode.ToUpper(r))
			upper = false
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
