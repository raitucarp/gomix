package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/value"
)

// TestUtilityValues checks the declarations of utilities against the CSS
// Tailwind CSS v4 writes for the same utility.
func TestUtilityValues(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want []string
	}{
		{"OutlineOffset(Px(2))", OutlineOffset(value.Px(2)), []string{"outline-offset:2px"}},
		{"OutlineOffset(Px(-2))", OutlineOffset(value.Px(-2)), []string{"outline-offset:-2px"}},
		{"OutlineOffset(Number(2))", OutlineOffset(value.Number(2)), []string{"outline-offset:2px"}},
		{"OutlineOffset()", OutlineOffset(), []string{"outline-offset:1px"}},

		{"SrOnly()", SrOnly(), []string{"overflow:hidden", "margin:-1px"}},
		{"Isolate()", Isolate(), []string{"isolation:isolate"}},
		{"IsolationAuto()", IsolationAuto(), []string{"isolation:auto"}},
		{"FieldSizingContent()", FieldSizingContent(), []string{"field-sizing:content"}},
		{"FieldSizingFixed()", FieldSizingFixed(), []string{"field-sizing:fixed"}},
		{"PointerEventsAuto()", PointerEventsAuto(), []string{"pointer-events:auto"}},
		{"TextNoWrap()", TextNoWrap(), []string{"text-wrap:nowrap"}},

		{"Duration(150)", Duration(150), []string{"transition-duration:150ms"}},
		{"Duration(1.5)", Duration(1.5), []string{"transition-duration:1.5ms"}},
		{"TransitionColors()", TransitionColors(), []string{
			"transition-property:color, background-color, border-color, outline-color, text-decoration-color, fill, stroke, --gradient-from, --gradient-via, --gradient-to",
			"transition-timing-function:var(--default-transition-timing-function)",
			"transition-duration:var(--default-transition-duration)",
		}},
		{"Transition()", Transition(), []string{"stroke, --gradient-from, --gradient-via, --gradient-to, opacity"}},
		{"EaseInitial()", EaseInitial(), []string{"transition-timing-function:initial"}},
		{"EaseOut()", EaseOut(), []string{"transition-timing-function:var(--ease-out)"}},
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
