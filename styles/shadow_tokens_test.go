package styles

import "testing"

// TestShadowsReadTheirOwnTokens checks that the shadow, inset, text and
// drop shadow utilities take their shape from the theme's shadow,
// inset-shadow, text-shadow and drop-shadow tokens, as in Tailwind CSS,
// with each colour in them replaced by their colour when one is set.
func TestShadowsReadTheirOwnTokens(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"Shadow2xs()", Shadow2xs(), ".c{--shadow:0 1px var(--shadow-color, rgb(0 0 0 / 0.05));" + wantBoxShadows + "}"},
		{"ShadowXs()", ShadowXs(), ".c{--shadow:0 1px 2px 0 var(--shadow-color, rgb(0 0 0 / 0.05));" + wantBoxShadows + "}"},
		{"ShadowSm()", ShadowSm(), ".c{--shadow:0 1px 3px 0 var(--shadow-color, rgb(0 0 0 / 0.1)), 0 1px 2px -1px var(--shadow-color, rgb(0 0 0 / 0.1));" + wantBoxShadows + "}"},
		{"ShadowMd()", ShadowMd(), ".c{--shadow:0 4px 6px -1px var(--shadow-color, rgb(0 0 0 / 0.1)), 0 2px 4px -2px var(--shadow-color, rgb(0 0 0 / 0.1));" + wantBoxShadows + "}"},
		{"ShadowLg()", ShadowLg(), ".c{--shadow:0 10px 15px -3px var(--shadow-color, rgb(0 0 0 / 0.1)), 0 4px 6px -4px var(--shadow-color, rgb(0 0 0 / 0.1));" + wantBoxShadows + "}"},
		{"ShadowXl()", ShadowXl(), ".c{--shadow:0 20px 25px -5px var(--shadow-color, rgb(0 0 0 / 0.1)), 0 8px 10px -6px var(--shadow-color, rgb(0 0 0 / 0.1));" + wantBoxShadows + "}"},
		{"Shadow2xl()", Shadow2xl(), ".c{--shadow:0 25px 50px -12px var(--shadow-color, rgb(0 0 0 / 0.25));" + wantBoxShadows + "}"},
		{"InsetShadow2xs()", InsetShadow2xs(), ".c{--inset-shadow:inset 0 1px var(--inset-shadow-color, rgb(0 0 0 / 0.05));" + wantBoxShadows + "}"},
		{"InsetShadowXs()", InsetShadowXs(), ".c{--inset-shadow:inset 0 1px 1px var(--inset-shadow-color, rgb(0 0 0 / 0.05));" + wantBoxShadows + "}"},
		{"InsetShadowSm()", InsetShadowSm(), ".c{--inset-shadow:inset 0 2px 4px var(--inset-shadow-color, rgb(0 0 0 / 0.05));" + wantBoxShadows + "}"},
		{"TextShadow2xs()", TextShadow2xs(), ".c{text-shadow:0px 1px 0px var(--text-shadow-color, rgb(0 0 0 / 0.15))}"},
		{"TextShadowXs()", TextShadowXs(), ".c{text-shadow:0px 1px 1px var(--text-shadow-color, rgb(0 0 0 / 0.2))}"},
		{"TextShadowSm()", TextShadowSm(), ".c{text-shadow:0px 1px 0px var(--text-shadow-color, rgb(0 0 0 / 0.075)), 0px 1px 1px var(--text-shadow-color, rgb(0 0 0 / 0.075)), 0px 2px 2px var(--text-shadow-color, rgb(0 0 0 / 0.075))}"},
		{"TextShadowMd()", TextShadowMd(), ".c{text-shadow:0px 1px 1px var(--text-shadow-color, rgb(0 0 0 / 0.1)), 0px 1px 2px var(--text-shadow-color, rgb(0 0 0 / 0.1)), 0px 2px 4px var(--text-shadow-color, rgb(0 0 0 / 0.1))}"},
		{"TextShadowLg()", TextShadowLg(), ".c{text-shadow:0px 1px 2px var(--text-shadow-color, rgb(0 0 0 / 0.1)), 0px 3px 2px var(--text-shadow-color, rgb(0 0 0 / 0.1)), 0px 4px 8px var(--text-shadow-color, rgb(0 0 0 / 0.1))}"},
		{"DropShadowXs()", DropShadowXs(), ".c{--drop-shadow:drop-shadow(0 1px 1px var(--drop-shadow-color, rgb(0 0 0 / 0.05)));" + wantFilters + "}"},
		{"DropShadowSm()", DropShadowSm(), ".c{--drop-shadow:drop-shadow(0 1px 2px var(--drop-shadow-color, rgb(0 0 0 / 0.15)));" + wantFilters + "}"},
		{"DropShadowMd()", DropShadowMd(), ".c{--drop-shadow:drop-shadow(0 3px 3px var(--drop-shadow-color, rgb(0 0 0 / 0.12)));" + wantFilters + "}"},
		{"DropShadowLg()", DropShadowLg(), ".c{--drop-shadow:drop-shadow(0 4px 4px var(--drop-shadow-color, rgb(0 0 0 / 0.15)));" + wantFilters + "}"},
		{"DropShadowXl()", DropShadowXl(), ".c{--drop-shadow:drop-shadow(0 9px 7px var(--drop-shadow-color, rgb(0 0 0 / 0.1)));" + wantFilters + "}"},
		{"DropShadow2xl()", DropShadow2xl(), ".c{--drop-shadow:drop-shadow(0 25px 25px var(--drop-shadow-color, rgb(0 0 0 / 0.15)));" + wantFilters + "}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}
