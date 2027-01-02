package styles

import "testing"

// TestShadowsReadTheirOwnTokens checks that the inset, text and drop
// shadows read the theme's inset-shadow, text-shadow and drop-shadow tokens,
// as in Tailwind CSS, not the box shadows.
func TestShadowsReadTheirOwnTokens(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"InsetShadow2xs()", InsetShadow2xs(), ".c{box-shadow:var(--inset-shadow-2xs)}"},
		{"InsetShadowXs()", InsetShadowXs(), ".c{box-shadow:var(--inset-shadow-xs)}"},
		{"InsetShadowSm()", InsetShadowSm(), ".c{box-shadow:var(--inset-shadow-sm)}"},
		{"TextShadow2xs()", TextShadow2xs(), ".c{text-shadow:var(--text-shadow-2xs)}"},
		{"TextShadowXs()", TextShadowXs(), ".c{text-shadow:var(--text-shadow-xs)}"},
		{"TextShadowSm()", TextShadowSm(), ".c{text-shadow:var(--text-shadow-sm)}"},
		{"TextShadowMd()", TextShadowMd(), ".c{text-shadow:var(--text-shadow-md)}"},
		{"TextShadowLg()", TextShadowLg(), ".c{text-shadow:var(--text-shadow-lg)}"},
		{"DropShadowXs()", DropShadowXs(), ".c{filter:drop-shadow(var(--drop-shadow-xs))}"},
		{"DropShadowSm()", DropShadowSm(), ".c{filter:drop-shadow(var(--drop-shadow-sm))}"},
		{"DropShadowMd()", DropShadowMd(), ".c{filter:drop-shadow(var(--drop-shadow-md))}"},
		{"DropShadowLg()", DropShadowLg(), ".c{filter:drop-shadow(var(--drop-shadow-lg))}"},
		{"DropShadowXl()", DropShadowXl(), ".c{filter:drop-shadow(var(--drop-shadow-xl))}"},
		{"DropShadow2xl()", DropShadow2xl(), ".c{filter:drop-shadow(var(--drop-shadow-2xl))}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}
