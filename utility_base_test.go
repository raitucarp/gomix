package gomix

import (
	"strings"
	"testing"
)

func TestUtilityBaseResetsBoxSizingAndHidden(t *testing.T) {
	for _, want := range []string{
		"box-sizing: border-box;",
		`[hidden]:where(:not([hidden="until-found"])) {`,
		"display: none !important;",
	} {
		if !strings.Contains(utilityBase, want) {
			t.Errorf("utility base lacks %q:\n%s", want, utilityBase)
		}
	}
	allElements := strings.Index(utilityBase, "::after")
	if boxSizing := strings.Index(utilityBase, "box-sizing"); allElements < 0 || boxSizing < allElements {
		t.Errorf("box-sizing must apply to every element and pseudo-element:\n%s", utilityBase)
	}
}

// The translate and ring utilities compose custom properties; registered,
// they start empty on every element instead of inheriting a parent's.
func TestUtilityBaseRegistersComposedProperties(t *testing.T) {
	app := newApplication(Web(PageAt("/")))
	style := pageStyle(t, get(t, app.getMuxRouter(), "/").Body.String())
	for _, name := range []string{"--translate-x", "--translate-y", "--translate-z", "--ring-shadow", "--inset-ring-shadow"} {
		if !strings.Contains(style, "@property "+name+"{") {
			t.Errorf("page does not register %s:\n%.400s", name, style)
		}
	}
}
