package theme

import (
	"strings"
	"testing"
)

func TestDarkModeCSSFollowsTheSystemAndThePickedScheme(t *testing.T) {
	css := DarkModeCSS(func(scope DarkModeScope) string {
		return scope(":root") + "{--a:1}" + scope("[data-palette=x]") + "{--b:2}"
	})
	want := "@media (prefers-color-scheme: dark){" +
		":root:not([data-color-scheme=light]){--a:1}:root:not([data-color-scheme=light]) [data-palette=x]{--b:2}}" +
		":root[data-color-scheme=dark]{--a:1}:root[data-color-scheme=dark] [data-palette=x]{--b:2}"
	if css != want {
		t.Errorf("DarkModeCSS =\n%s\nwant\n%s", css, want)
	}
}

func TestColorSchemeCSSFollowsThePickedScheme(t *testing.T) {
	want := ":root{color-scheme:light dark}:root[data-color-scheme=light]{color-scheme:light}:root[data-color-scheme=dark]{color-scheme:dark}"
	if got := ColorSchemeCSS(); got != want {
		t.Errorf("ColorSchemeCSS = %s, want %s", got, want)
	}
}

// A selector that starts at the root stays on the root inside the dark
// scope, and one that is not the root goes below it.
func TestDarkModeScopeKeepsRootSelectors(t *testing.T) {
	css := DarkModeCSS(func(scope DarkModeScope) string {
		return scope(":root[data-mode]") + "|" + scope(":root .card") + "|" + scope(".card") + ";"
	})
	for _, want := range []string{
		systemDarkScope + "[data-mode]|" + systemDarkScope + " :root .card|" + systemDarkScope + " .card;",
		pickedDarkScope + "[data-mode]|",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %q in %s", want, css)
		}
	}
}
