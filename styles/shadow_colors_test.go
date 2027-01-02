package styles

import "testing"

// TestShadowsColoredBy checks which part of a shadow is its colour: the
// part that is neither a length nor inset, the current colour when there
// is none, and nothing at all in what is not a shadow.
func TestShadowsColoredBy(t *testing.T) {
	cases := []struct {
		shadows string
		want    string
	}{
		{"0 1px 2px red", "0 1px 2px var(--shadow-color, red)"},
		{"0 1px 2px rgb(0 0 0 / 0.1), 0 0 1px #000", "0 1px 2px var(--shadow-color, rgb(0 0 0 / 0.1)), 0 0 1px var(--shadow-color, #000)"},
		{"red 0 1px 2px", "var(--shadow-color, red) 0 1px 2px"},
		{"inset 0 1px 2px oklch(0.5 0.1 200 / 50%)", "inset 0 1px 2px var(--shadow-color, oklch(0.5 0.1 200 / 50%))"},
		{"0 calc(1px * 2) -3px var(--edge)", "0 calc(1px * 2) -3px var(--shadow-color, var(--edge))"},
		{"0 .5rem 1rem", "0 .5rem 1rem var(--shadow-color, currentcolor)"},
		{"var(--shadow-3)", "var(--shadow-3)"},
		{"none", "none"},
	}
	for _, c := range cases {
		if got := shadowsColoredBy(c.shadows, shadowColorProp); got != c.want {
			t.Errorf("shadowsColoredBy(%q):\n got %q\nwant %q", c.shadows, got, c.want)
		}
	}
	if got, want := insetShadowsColoredBy("0 1px 2px red, inset 0 0 1px blue", insetShadowColorProp),
		"inset 0 1px 2px var(--inset-shadow-color, red), inset 0 0 1px var(--inset-shadow-color, blue)"; got != want {
		t.Errorf("insetShadowsColoredBy:\n got %q\nwant %q", got, want)
	}
}
