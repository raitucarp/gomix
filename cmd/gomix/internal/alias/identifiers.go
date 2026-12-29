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
// GoogleFontAbel, Htmx + Addon -> HtmxAddon, Alpine + Alpine -> Alpine,
// Bs + Bs0Circle -> Bs0Circle.
func joinPrefix(prefix, name string) string {
	if startsWithWord(name, prefix) {
		return name
	}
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

// prefixed puts prefix in front of name for a renamed alias, without
// repeating words name already starts with: Html + Caption -> HtmlCaption,
// ComponentsAccordion + AccordionItem -> ComponentsAccordionItem,
// ComponentsIcon + Icon -> ComponentsIcon, Bs + Bs0Circle -> Bs0Circle.
func prefixed(prefix, name string) string {
	if startsWithWord(name, prefix) {
		return name
	}
	pw, nw := words(prefix), words(name)
	for k := min(len(pw), len(nw)); k > 0; k-- {
		if strings.Join(pw[len(pw)-k:], "") == strings.Join(nw[:k], "") {
			return prefix + strings.Join(nw[k:], "")
		}
	}
	return prefix + name
}

// startsWithWord reports whether name starts with prefix followed by the
// start of another word (a capital or a digit) or by nothing: Bs0Circle
// and BsAlarm start with Bs, Bsod does not.
func startsWithWord(name, prefix string) bool {
	rest, found := strings.CutPrefix(name, prefix)
	if !found || prefix == "" {
		return false
	}
	if rest == "" {
		return true
	}
	next := []rune(rest)[0]
	return unicode.IsUpper(next) || unicode.IsDigit(next)
}

// leadingWord is the first word of a name without the digits that end it:
// Bs0Circle and Bs123 both lead with Bs.
func leadingWord(name string) string {
	return strings.TrimRightFunc(words(name)[0], unicode.IsDigit)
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
