package styles

import (
	"maps"
	"slices"
	"strings"
)

// ExtractCSSFromStyle renders collected styles as CSS rules.
//
// variantClassMap maps a variant name ("default", "hover", "dark:hover",
// "has-1a2b3c4d") to the selectors styled under it, in document order, and
// variantPropsMap holds each selector's declarations for that variant
// ("color:red;padding:1rem").
//
// The result has one entry per variant, in rule order (see variantOrder),
// so that responsive and state rules override base rules as intended.
// Variants that cannot be rendered, such as Has without a SelectorParam,
// are left out.
func ExtractCSSFromStyle(variantClassMap map[string][]string, variantPropsMap map[string]map[string]string) []string {
	names := slices.Collect(maps.Keys(variantClassMap))
	sortVariantNames(names)

	css := make([]string, 0, len(names))
	for _, name := range names {
		spec, ok := specOfName(name)
		if !ok {
			continue
		}

		var rules []string
		for _, selector := range variantClassMap[name] {
			declarations := orderDeclarations(variantPropsMap[name][selector])
			if declarations == "" {
				continue
			}
			rules = append(rules, spec.rule(selector, declarations))
		}
		if len(rules) == 0 {
			continue
		}
		css = append(css, spec.wrap(strings.Join(rules, "\n")))
	}
	return css
}

// specOfName resolves a variant name, which may be a chain joined by ":",
// to its composed spec.
func specOfName(name string) (variantSpec, bool) {
	if name == "" {
		return composeVariants([]StyleVariant{defaultVar})
	}
	parts := strings.Split(name, ":")
	chain := make([]StyleVariant, len(parts))
	for i, part := range parts {
		chain[i] = VariantNameOfAttr(part)
	}
	return composeVariants(chain)
}
