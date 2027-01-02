package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/value"
)

// Space utilities style every child but the last, as Tailwind CSS does.
func TestSpaceBetweenChildren(t *testing.T) {
	cases := []struct {
		name string
		prop []ApplyProp
		want []string
	}{
		{"SpaceX(4)", []ApplyProp{SpaceX(4)}, []string{
			":where(.c > :not(:last-child))",
			"--space-x-reverse:0",
			"margin-inline-start:calc(calc(var(--spacing) * 4) * var(--space-x-reverse))",
			"margin-inline-end:calc(calc(var(--spacing) * 4) * calc(1 - var(--space-x-reverse)))",
		}},
		{"SpaceY(2) SpaceYReverse()", []ApplyProp{SpaceY(2), SpaceYReverse()}, []string{
			"--space-y-reverse:1",
			"margin-block-start:calc(calc(var(--spacing) * 2) * var(--space-y-reverse))",
		}},
		{"NegSpaceXPx()", []ApplyProp{NegSpaceXPx()}, []string{"margin-inline-end:calc(-1px * calc(1 - var(--space-x-reverse)))"}},
		{"SpaceYBy(Rem(1))", []ApplyProp{SpaceYBy(value.Rem(1))}, []string{"margin-block-end:calc(1rem * calc(1 - var(--space-y-reverse)))"}},
	}
	for _, c := range cases {
		css := renderCSS(t, ".c", c.prop...)
		for _, want := range c.want {
			if !strings.Contains(css, want) {
				t.Errorf("%s: want %q in:\n%s", c.name, want, css)
			}
		}
	}
}
