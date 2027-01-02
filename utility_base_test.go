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

// The utilities compose custom properties, such as the axes of translate;
// registered, they start at their initial value on every element instead
// of inheriting a parent's.
func TestUtilityBaseRegistersComposedProperties(t *testing.T) {
	app := newApplication(Web(PageAt("/")))
	style := pageStyle(t, get(t, app.handler(), "/").Body.String())
	names := []string{
		"--translate-x", "--translate-y", "--translate-z",
		"--shadow", "--inset-shadow", "--ring-shadow", "--inset-ring-shadow", "--ring-offset-shadow", "--ring-offset-width",
		"--shadow-color", "--inset-shadow-color", "--ring-color", "--inset-ring-color", "--ring-offset-color",
		"--text-shadow-color", "--drop-shadow-color",
		"--rotate-x", "--rotate-y", "--rotate-z", "--skew-x", "--skew-y",
		"--scale-x", "--scale-y", "--scale-z", "--border-spacing-x", "--border-spacing-y",
		"--divide-x-reverse", "--divide-y-reverse", "--scroll-snap-strictness",
		"--gradient-from", "--gradient-via", "--gradient-to",
		"--gradient-from-position", "--gradient-via-position", "--gradient-to-position",
		"--gradient-stops", "--gradient-via-stops", "--gradient-position",
		"--mask-linear-position", "--mask-conic-position",
		"--mask-radial-shape", "--mask-radial-size", "--mask-radial-position",
		"--blur", "--brightness", "--contrast", "--grayscale", "--hue-rotate", "--invert", "--saturate", "--sepia", "--drop-shadow",
		"--backdrop-blur", "--backdrop-brightness", "--backdrop-contrast", "--backdrop-grayscale", "--backdrop-hue-rotate",
		"--backdrop-invert", "--backdrop-opacity", "--backdrop-saturate", "--backdrop-sepia",
	}
	for _, gradient := range []string{"linear", "top", "right", "bottom", "left", "radial", "conic"} {
		names = append(names, "--mask-"+gradient)
		for _, stop := range []string{"from", "to", "from-color", "to-color"} {
			names = append(names, "--mask-"+gradient+"-"+stop)
		}
	}
	for _, name := range names {
		if !strings.Contains(style, "@property "+name+"{") {
			t.Errorf("page does not register %s:\n%.400s", name, style)
		}
	}
}
