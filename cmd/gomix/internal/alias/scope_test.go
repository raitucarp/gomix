package alias

import (
	"strings"
	"testing"
)

func TestExpandAndExclude(t *testing.T) {
	got := expand([]string{"addons/htmx", " theme/presets/openprops ", "", "example.com/x"})
	want := []string{Module + "/addons/htmx", Module + "/theme/presets/openprops", "example.com/x"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("expand = %v, want %v", got, want)
	}

	ex := expand([]string{"components/...", "styles"})
	for path, want := range map[string]bool{
		Module + "/components":        true,
		Module + "/components/layout": true,
		Module + "/componentsx":       false,
		Module + "/styles":            true,
		Module + "/styles/sub":        false,
	} {
		if got := excluded(path, ex); got != want {
			t.Errorf("excluded(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestNamedMatchesOnlyExactPatterns(t *testing.T) {
	internal := Module + "/components/internal/behavior"
	if !named(internal, []string{Module + "/element", internal}) {
		t.Error("an internal package listed by name was not allowed")
	}
	if named(internal, []string{Module + "/components/..."}) {
		t.Error("a wildcard pattern allowed an internal package")
	}
}
