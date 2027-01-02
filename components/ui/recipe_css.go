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
// A component usually sets its variant keys on the root element, and some
// set them on a part itself (a group marks each item with its position), so
// a variant's style for another part selects that part either inside a root
// with the key's value or carrying the value itself.
func (r *Recipe) CSS(t *theme.Theme) []string {
	return r.CSSWithin(t, "")
}

// CSSWithin compiles the recipe like CSS, with every selector inside
// scope, such as [data-design="harbour"], so the rules style only the
// components below an element. An empty scope gives the rules CSS gives.
//
// The rules are compiled once for each theme and scope and kept until a
// glyph is replaced, so the pages using a recipe share the work.
func (r *Recipe) CSSWithin(t *theme.Theme, scope string) []string {
	return r.compiledRules(t, scope)
}

// compile compiles the recipe's rules for the theme inside scope.
func (r *Recipe) compile(t *theme.Theme, scope string) []string {
	if scope != "" {
		scope += " "
	}
	var rules []string
	add := func(parts []PartProps, condition string) {
		for _, p := range parts {
			selector := "." + r.ClassOf(p.part) + condition
			if condition != "" && p.part != RootPart {
				part := "." + r.ClassOf(p.part)
				selector = ":is(." + r.ClassOf(RootPart) + condition + " " + part + "," + part + condition + ")"
			}
			rules = append(rules, styles.Rules(t, scope+selector, p.props...)...)
		}
	}

	add(r.base, "")
	for _, v := range r.variants {
		condition := attributeSelector(v.key, v.value)
		if r.unwritten(v.key) && r.defaults[v.key] == v.value {
			// A root without the attribute has the default.
			condition = ":is(" + condition + ",:not([data-" + string(v.key) + "]))"
		}
		add(v.parts, condition)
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
