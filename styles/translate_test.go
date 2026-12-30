package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/value"
)

// TestTranslateAxesCombine checks that each axis has its own custom
// property and translate reads them all, so axes set apart combine.
func TestTranslateAxesCombine(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want []string
	}{
		{"TranslateX(4)", TranslateX(4), []string{
			"--translate-x:calc(var(--spacing) * 4)",
			"translate:var(--translate-x, 0) var(--translate-y, 0)",
		}},
		{"TranslateX(2.5)", TranslateX(2.5), []string{"--translate-x:calc(var(--spacing) * 2.5)"}},
		{"TranslateY(4)", TranslateY(4), []string{
			"--translate-y:calc(var(--spacing) * 4)",
			"translate:var(--translate-x, 0) var(--translate-y, 0)",
		}},
		{"TranslateY(Px(3))", TranslateY(value.Px(3)), []string{"--translate-y:3px"}},
		{"NegTranslateX(4)", NegTranslateX(4), []string{"--translate-x:calc(var(--spacing) * -4)"}},
		{"TranslateXFull()", TranslateXFull(), []string{"--translate-x:100%"}},
		{"Translate(4)", Translate(4), []string{
			"--translate-x:calc(var(--spacing) * 4)",
			"--translate-y:calc(var(--spacing) * 4)",
			"translate:var(--translate-x, 0) var(--translate-y, 0)",
		}},
		{"TranslateZ(4)", TranslateZ(4), []string{
			"--translate-z:calc(var(--spacing) * 4)",
			"translate:var(--translate-x, 0) var(--translate-y, 0) var(--translate-z, 0)",
		}},
	}
	for _, c := range cases {
		css := renderCSS(t, ".c", c.prop)
		for _, want := range c.want {
			if !strings.Contains(css, want) {
				t.Errorf("%s: want %q in:\n%s", c.name, want, css)
			}
		}
	}
}
