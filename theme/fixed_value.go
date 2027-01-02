package theme

import "strings"

// FixedValue returns the value the theme gives a variable on the whole
// page, for a style that writes the value itself instead of reading the
// variable, such as a shadow whose colour another variable replaces. As in
// RawCSS, a Custom variable of the same name wins over the namespaced one.
// It reports false when the theme does not set the variable, or when a
// condition such as dark mode gives it another value, since the value then
// depends on where the page is read. A nil theme, which a style an
// element applies outside a recipe has, sets nothing.
func (t *Theme) FixedValue(namespace Namespace, class string) (string, bool) {
	if t == nil {
		return "", false
	}
	name := strings.TrimPrefix(t.VarKey(namespace, class), "--")
	for _, tokens := range t.conditions {
		if _, found := tokens.variables[Custom][name]; found {
			return "", false
		}
		if _, found := tokens.variables[namespace][class]; found {
			return "", false
		}
	}
	if value, found := t.variables[Custom][name]; found {
		return value, true
	}
	value, found := t.variables[namespace][class]
	return value, found
}
