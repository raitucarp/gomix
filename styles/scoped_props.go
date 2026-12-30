package styles

import (
	"maps"
	"slices"
	"strings"
)

// Some utilities declare properties that belong to a different rule than
// the element's own:
//
//   - space-x-* and divide-* style the element's children; they write the
//     key as "& > :not(:last-child) | border-color".
//   - Container sets max-width per breakpoint; it writes the key as
//     "@media (width >= 40rem) | max-width".
//
// routeScopedProps moves such declarations under the variant for that
// selector or at-rule, so they render as real rules:
// ":where(.c > :not(:last-child)){border-color:...}" and
// "@media (width >= 40rem){.c{max-width:40rem}}".

const scopeSeparator = " | "

// childSelectorVariants maps the selector part of a key to its variant.
var childSelectorVariants = map[string]StyleVariant{
	"& > :not(:last-child)": notLastChild,
}

// atRuleVariants maps an at-rule prelude ("@media (width >= 40rem)") to the
// variant that wraps a rule in exactly that at-rule.
var atRuleVariants = func() map[string]StyleVariant {
	byPrelude := map[string]StyleVariant{}
	for _, v := range variantOrder {
		spec, ok := parseVariant(v)
		if ok && len(spec.atRules) == 1 && spec.selector == "&" {
			byPrelude[spec.atRules[0]] = v
		}
	}
	return byPrelude
}()

// notLastChildProp is the key for prop applied to every child but the last.
func notLastChildProp(prop Prop) string {
	return "& > :not(:last-child)" + scopeSeparator + string(prop)
}

// scopeVariant returns the variant for the scope part of a key.
func scopeVariant(scope string) (StyleVariant, bool) {
	if v, ok := childSelectorVariants[scope]; ok {
		return v, true
	}
	v, ok := atRuleVariants[scope]
	return v, ok
}

// routeScopedProps moves scoped declarations out of each variant's props
// into the scope's variant, chained after the variant they were written in
// (md -> md:not-last-child).
func routeScopedProps(all map[StyleVariant]Props) {
	for _, variant := range slices.Sorted(maps.Keys(all)) {
		for _, key := range slices.Sorted(maps.Keys(all[variant])) {
			scope, prop, ok := strings.Cut(string(key), scopeSeparator)
			if !ok {
				continue
			}
			scoped, known := scopeVariant(scope)
			if !known {
				continue
			}
			value := all[variant][key]
			delete(all[variant], key)

			target := scoped
			if variant != defaultVar {
				target = StyleVariant(variant.Name() + ":" + scoped.Name())
			}
			if all[target] == nil {
				all[target] = make(Props)
			}
			all[target][Prop(prop)] = value
		}
	}
}
