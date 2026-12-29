package styles

import (
	"maps"
	"slices"
	"strings"

	"github.com/raitucarp/gomix/theme"
)

// Rules renders props as CSS rules for selector, in rule order (see
// variantOrder). Variants inside props are applied to the selector, so
// Rules(t, ".btn", Bg(...), Hover(...), Md(...)) yields the base rule, the
// :hover rule and the min-width media rule, in that order.
func Rules(styleTheme *theme.Theme, selector string, props ...ApplyProp) []string {
	classes := map[string][]string{}
	declarations := map[string]map[string]string{}
	for variant, variantProps := range ApplyStyle(styleTheme, props...) {
		if len(variantProps) == 0 {
			continue
		}
		name := variant.Name()
		list := make([]string, 0, len(variantProps))
		for _, key := range slices.Sorted(maps.Keys(variantProps)) {
			list = append(list, string(key)+":"+variantProps[key])
		}
		classes[name] = []string{selector}
		declarations[name] = map[string]string{selector: strings.Join(list, ";")}
	}
	return ExtractCSSFromStyle(classes, declarations)
}
