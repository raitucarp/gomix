package styles

import "strings"

// variantSpec is the structured form of a variant: the at-rules it wraps a
// rule in (outermost first) and a selector template in which & stands for
// the selector being styled.
//
//	"@media (hover: hover) { &:hover { %s } }"
//	-> atRules ["@media (hover: hover)"], selector "&:hover"
type variantSpec struct {
	atRules  []string
	selector string
}

// parseVariant reads a variant template. It reports false for templates
// that are not variants, and for parameterized templates ("&:has(...)")
// whose parameter was never given, since those would produce invalid CSS.
func parseVariant(v StyleVariant) (variantSpec, bool) {
	s := string(v)
	end := strings.Index(s, "%s")
	if end < 0 || strings.Contains(s, "...") || strings.Contains(s, "…") {
		return variantSpec{}, false
	}

	spec := variantSpec{selector: "&"}
	for _, part := range strings.Split(s[:end], "{") {
		part = strings.TrimSpace(part)
		switch {
		case part == "":
		case strings.HasPrefix(part, "@"):
			spec.atRules = append(spec.atRules, part)
		default:
			spec.selector = part
		}
	}
	return spec, true
}

// composeVariants combines a chain of variants, outermost first, as written
// in Dark(Hover(First(...))): at-rules nest in order and each selector is
// applied to the result of the previous one, giving "&:hover:first-child"
// inside "@media (prefers-color-scheme: dark)".
func composeVariants(chain []StyleVariant) (variantSpec, bool) {
	out := variantSpec{selector: "&"}
	for _, v := range chain {
		spec, ok := parseVariant(v)
		if !ok {
			return variantSpec{}, false
		}
		out.atRules = append(out.atRules, spec.atRules...)
		out.selector = strings.ReplaceAll(spec.selector, "&", out.selector)
	}
	return out, true
}

// rule renders the declarations for one selector under the spec.
func (s variantSpec) rule(selector, declarations string) string {
	return strings.ReplaceAll(s.selector, "&", selector) + "{" + declarations + "}"
}

// wrap nests body in the spec's at-rules.
func (s variantSpec) wrap(body string) string {
	for i := len(s.atRules) - 1; i >= 0; i-- {
		body = s.atRules[i] + "{" + body + "}"
	}
	return body
}
