package ui

import (
	"maps"
	"slices"
	"strings"

	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
)

// ClassOf returns the class name of a part.
func (r *Recipe) ClassOf(part string) string {
	if part == RootPart {
		return "gomix-" + r.name
	}
	return "gomix-" + r.name + "__" + part
}

// CSS compiles the recipe to CSS rules: base styles, then variants, then
// compound variants, each in declaration order, so that later rules win
// over earlier ones of equal specificity.
//
// Variant keys are set on the root element only, so a variant's style for
// another part selects that part inside a root with the key's value.
func (r *Recipe) CSS(t *theme.Theme) []string {
	var rules []string
	add := func(parts []PartProps, condition string) {
		for _, p := range parts {
			selector := "." + r.ClassOf(p.part) + condition
			if condition != "" && p.part != RootPart {
				selector = "." + r.ClassOf(RootPart) + condition + " ." + r.ClassOf(p.part)
			}
			rules = append(rules, styles.Rules(t, selector, p.props...)...)
		}
	}

	add(r.base, "")
	for _, v := range r.variants {
		add(v.parts, attributeSelector(v.key, v.value))
	}
	for _, c := range r.compounds {
		condition := ""
		for _, key := range slices.Sorted(maps.Keys(c.when)) {
			condition += attributeSelector(key, c.when[key])
		}
		add(c.parts, condition)
	}
	return rules
}

// attributeSelector selects elements whose data-<key> is value.
func attributeSelector(key VariantKey, value string) string {
	return "[data-" + string(key) + `="` + strings.ReplaceAll(value, `"`, `\"`) + `"]`
}
