package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/value"
)

// TestRingsDrawABoxShadow checks that Ring and InsetRing draw, together,
// in the ring color, taking a plain number as pixels.
func TestRingsDrawABoxShadow(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want []string
	}{
		{"Ring()", Ring(), []string{
			"--ring-shadow:0 0 0 1px var(--ring-color, currentcolor)",
			"box-shadow:var(--inset-ring-shadow, 0 0 #0000), var(--ring-shadow, 0 0 #0000)",
		}},
		{"Ring(Number(2))", Ring(value.Number(2)), []string{"--ring-shadow:0 0 0 2px var(--ring-color, currentcolor)"}},
		{"Ring(Px(2))", Ring(value.Px(2)), []string{"--ring-shadow:0 0 0 2px var(--ring-color, currentcolor)"}},
		{"InsetRing(Number(2))", InsetRing(value.Number(2)), []string{
			"--inset-ring-shadow:inset 0 0 0 2px var(--inset-ring-color, currentcolor)",
			"box-shadow:var(--inset-ring-shadow, 0 0 #0000), var(--ring-shadow, 0 0 #0000)",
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
