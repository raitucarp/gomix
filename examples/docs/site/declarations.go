package site

import (
	"sort"
	"strings"
)

// Declarations writes the CSS that utilities give an element with the
// site's theme, one declaration a line, in property order: what a page
// would put in the element's rule. Declarations a variant applies start
// with the variant's selector.
func Declarations(utilities ...ApplyProp) string {
	byVariant := ApplyStyle(siteTheme, utilities...)
	variants := make([]string, 0, len(byVariant))
	for variant, properties := range byVariant {
		if len(properties) > 0 {
			variants = append(variants, string(variant))
		}
	}
	sort.Strings(variants)
	var lines []string
	for _, variant := range variants {
		properties := byVariant[StyleVariant(variant)]
		names := make([]string, 0, len(properties))
		for property := range properties {
			names = append(names, string(property))
		}
		sort.Strings(names)
		prefix := ""
		if variant != plainVariant() {
			prefix = strings.TrimSpace(strings.TrimSuffix(variant, "{ %s }")) + " "
		}
		for _, name := range names {
			lines = append(lines, prefix+name+": "+properties[Prop(name)]+";")
		}
	}
	return strings.Join(lines, "\n")
}

// plainVariant is the name ApplyStyle gives declarations no variant
// wraps: the one name it returns for no utilities.
func plainVariant() string {
	for variant := range ApplyStyle(siteTheme) {
		return string(variant)
	}
	return ""
}
