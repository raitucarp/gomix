package theme

import "strings"

// ColorSchemeAttribute is the attribute on the root element that picks a
// colour scheme for the page, overriding the reader's system setting:
// data-color-scheme="light" or data-color-scheme="dark". Without it, the
// page follows the system setting.
const ColorSchemeAttribute = "data-color-scheme"

// The values ColorSchemeAttribute takes.
const (
	ColorSchemeLight = "light"
	ColorSchemeDark  = "dark"
)

// systemDarkScope is the root while the system prefers dark and the page has
// not picked light.
const systemDarkScope = ":root:not([" + ColorSchemeAttribute + "=" + ColorSchemeLight + "])"

// pickedDarkScope is the root once the page has picked dark.
const pickedDarkScope = ":root[" + ColorSchemeAttribute + "=" + ColorSchemeDark + "]"

// DarkModeScope places a selector inside a dark-mode scope: the root itself
// for ":root" or a selector that starts with it, such as ":root[lang]", or
// an element below it.
type DarkModeScope func(selector string) string

// DarkModeCSS writes dark-mode rules twice: under the system's dark
// preference, unless the page picked light, and whenever the page picked
// dark. rules writes the rules for one scope, placing each selector with
// the scope it is given, so ":root{...}" becomes the scoped root.
func DarkModeCSS(rules func(scope DarkModeScope) string) string {
	return DarkMode + "{" + rules(scopedTo(systemDarkScope)) + "}" + rules(scopedTo(pickedDarkScope))
}

// ColorSchemeCSS sets the color-scheme property the page's colour scheme
// implies, so form controls and scroll bars follow it too.
func ColorSchemeCSS() string {
	return ":root{color-scheme:light dark}" +
		":root[" + ColorSchemeAttribute + "=" + ColorSchemeLight + "]{color-scheme:light}" +
		pickedDarkScope + "{color-scheme:dark}"
}

func scopedTo(root string) DarkModeScope {
	return func(selector string) string {
		if rest, onRoot := strings.CutPrefix(selector, ":root"); onRoot && !strings.HasPrefix(rest, " ") {
			return root + rest
		}
		return root + " " + selector
	}
}
