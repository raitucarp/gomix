package styles

import (
	"strings"
	"testing"
)

func TestSpacingTakesFractionalSteps(t *testing.T) {
	steps := 3
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"P(0.5)", P(0.5), "padding:calc(var(--spacing) * 0.5)"},
		{"Px(1.5)", Px(1.5), "padding-inline:calc(var(--spacing) * 1.5)"},
		{"NegMt(2.5)", NegMt(2.5), "margin-top:calc(var(--spacing) * -2.5)"},
		{"Gap(float32(0.1))", Gap(float32(0.1)), "gap:calc(var(--spacing) * 0.1)"},
		{"W(steps)", W(steps), "width:calc(var(--spacing) * 3)"},
		{"Size(1.5)", Size(1.5), "height:calc(var(--spacing) * 1.5)"},
		{"Leading(6.5)", Leading(6.5), "line-height:calc(var(--spacing) * 6.5)"},
		{"TextBase(7.5)", TextBase(7.5), "line-height:calc(var(--spacing) * 7.5)"},
		{"SizeFraction(0.5)", SizeFraction(0.5), "width:calc(0.5 * 100%)"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); !strings.Contains(css, c.want) {
			t.Errorf("%s: want %q in:\n%s", c.name, c.want, css)
		}
	}
}
