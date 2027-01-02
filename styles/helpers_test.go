package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
)

// renderCSS styles selector with props and returns the extracted CSS, the
// same way the global stylesheet is built.
func renderCSS(t *testing.T, selector string, props ...ApplyProp) string {
	t.Helper()
	return strings.Join(Rules(theme.Default, selector, props...), "\n")
}

func color(c string) ApplyProp { return CSSProperty("color", c) }

// computedValue styles an element with props, in that order, and resolves
// property the way a browser substitutes its variables, with the spaces
// between its parts collapsed, as a browser serializes it. It reports false
// when the declaration is invalid, a variable being neither set nor given
// a fallback.
func computedValue(props []ApplyProp, property string) (string, bool) {
	declarations := ApplyStyle(theme.Default, props...)[defaultVar]
	computed := map[string]string{}
	for name, propertyValue := range declarations {
		computed[string(name)] = propertyValue
	}
	resolved, valid := substituteVariables(computed, computed[property])
	return strings.Join(strings.Fields(resolved), " "), valid
}

// everyOrder returns every order of props.
func everyOrder(props []ApplyProp) [][]ApplyProp {
	if len(props) <= 1 {
		return [][]ApplyProp{props}
	}
	var orders [][]ApplyProp
	for index := range props {
		rest := append(append([]ApplyProp{}, props[:index]...), props[index+1:]...)
		for _, order := range everyOrder(rest) {
			orders = append(orders, append([]ApplyProp{props[index]}, order...))
		}
	}
	return orders
}
