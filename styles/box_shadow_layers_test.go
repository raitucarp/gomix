package styles

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
)

// TestShadowUtilityValues checks the declarations of the shadow utilities
// given a value, and of their colours, against the CSS Tailwind CSS v4
// writes for the same utility.
func TestShadowUtilityValues(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"ShadowNone()", ShadowNone(), ".c{--shadow:0 0 #0000;" + wantBoxShadows + "}"},
		{"Shadow(Literal)", Shadow(value.Literal("0 2px 4px red")), ".c{--shadow:0 2px 4px var(--shadow-color, red);" + wantBoxShadows + "}"},
		{"Shadow(Literal without colour)", Shadow(value.Literal("0 2px 4px")), ".c{--shadow:0 2px 4px var(--shadow-color, currentcolor);" + wantBoxShadows + "}"},
		{"Shadow(Property)", Shadow(value.Property("shadow-3")), ".c{--shadow:var(--shadow-3);" + wantBoxShadows + "}"},
		{"InsetShadowNone()", InsetShadowNone(), ".c{--inset-shadow:0 0 #0000;" + wantBoxShadows + "}"},
		{"InsetShadow(Literal)", InsetShadow(value.Literal("0 1px 2px #0002")), ".c{--inset-shadow:inset 0 1px 2px var(--inset-shadow-color, #0002);" + wantBoxShadows + "}"},
		{"InsetShadow(Literal inset)", InsetShadow(value.Literal("inset 0 1px 2px #0002")), ".c{--inset-shadow:inset 0 1px 2px var(--inset-shadow-color, #0002);" + wantBoxShadows + "}"},
		{"ShadowColor(Hex)", ShadowColor(value.Hex("#0ea5e9")), ".c{--shadow-color:#0ea5e9}"},
		{"ShadowSky(500)", ShadowSky(500), ".c{--shadow-color:var(--color-sky-500)}"},
		{"ShadowEmerald(500)", ShadowEmerald(500), ".c{--shadow-color:var(--color-emerald-500)}"},
		{"InsetShadowRed(500)", InsetShadowRed(500), ".c{--inset-shadow-color:var(--color-red-500)}"},
		{"TextShadow(Literal)", TextShadow(value.Literal("0 1px 2px red, 0 0 1px blue")), ".c{text-shadow:0 1px 2px var(--text-shadow-color, red), 0 0 1px var(--text-shadow-color, blue)}"},
		{"TextShadowSky(500)", TextShadowSky(500), ".c{--text-shadow-color:var(--color-sky-500)}"},
		{"DropShadow(Literal)", DropShadow(value.Literal("0 1px 2px red, 0 0 1px blue")), ".c{--drop-shadow:drop-shadow(0 1px 2px var(--drop-shadow-color, red)) drop-shadow(0 0 1px var(--drop-shadow-color, blue));" + wantFilters + "}"},
		{"DropShadow(Property)", DropShadow(value.Property("glow")), ".c{--drop-shadow:drop-shadow(var(--glow));" + wantFilters + "}"},
		{"DropShadowSky(500)", DropShadowSky(500), ".c{--drop-shadow-color:var(--color-sky-500)}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}

// TestShadowOfAThemeThatChangesIt checks that a shadow size the theme
// changes in dark mode is read through its variable, so dark mode still
// changes it.
func TestShadowOfAThemeThatChangesIt(t *testing.T) {
	changing := theme.Extend(theme.Default, theme.DarkVariable(theme.Shadow, "md", "0 4px 6px -1px rgb(0 0 0 / 0.5)"))
	css := strings.Join(Rules(changing, ".c", ShadowMd()), "\n")
	if want := ".c{--shadow:var(--shadow-md);" + wantBoxShadows + "}"; css != want {
		t.Errorf("ShadowMd() with a dark shadow:\n got %s\nwant %s", css, want)
	}
}

// TestBoxShadowsCombineInAnyOrder resolves the box shadow of an element
// the way a browser substitutes its variables, and checks that a shadow,
// an inset shadow, a ring, an inset ring, a ring offset and their colours
// combine whatever order the utilities are given in.
func TestBoxShadowsCombineInAnyOrder(t *testing.T) {
	none := "0 0 #0000"
	shadow := Shadow(value.Literal("0 1px 3px rgb(0 0 0 / 0.1)"))
	shadowDrawn := "0 1px 3px rgb(0 0 0 / 0.1)"
	cases := []struct {
		name  string
		props []ApplyProp
		want  string
	}{
		{"shadow, ring", []ApplyProp{shadow, Ring(value.Number(2))},
			none + ", " + none + ", " + none + ", 0 0 0 calc(2px + 0px) currentcolor, " + shadowDrawn},
		{"shadow, ring colour", []ApplyProp{shadow, Ring(), RingColor(value.Hex("#0ea5e9"))},
			none + ", " + none + ", " + none + ", 0 0 0 calc(1px + 0px) #0ea5e9, " + shadowDrawn},
		{"shadow colour", []ApplyProp{shadow, ShadowColor(value.Hex("#0ea5e9"))},
			none + ", " + none + ", " + none + ", " + none + ", 0 1px 3px #0ea5e9"},
		{"inset shadow, inset ring", []ApplyProp{InsetShadow(value.Literal("0 2px 4px #0002")), InsetRing(), InsetRingColor(value.Hex("#10b981"))},
			"inset 0 2px 4px #0002, inset 0 0 0 1px #10b981, " + none + ", " + none + ", " + none},
		{"inset shadow colour", []ApplyProp{InsetShadow(value.Literal("0 2px 4px #0002")), InsetShadowColor(value.Hex("#14b8a6"))},
			"inset 0 2px 4px #14b8a6, " + none + ", " + none + ", " + none + ", " + none},
		{"ring offset", []ApplyProp{shadow, Ring(value.Number(2)), RingOffset(value.Number(4)), RingOffsetColor(value.Hex("#111"))},
			none + ", " + none + ", 0 0 0 4px #111, 0 0 0 calc(2px + 4px) currentcolor, " + shadowDrawn},
		{"shadow none after a ring", []ApplyProp{Ring(), ShadowNone()},
			none + ", " + none + ", " + none + ", 0 0 0 calc(1px + 0px) currentcolor, " + none},
	}
	for _, c := range cases {
		for _, order := range everyOrder(c.props) {
			got, valid := computedValue(order, "box-shadow")
			if !valid || got != c.want {
				t.Errorf("%s: box-shadow resolves to %q (valid %v), want %q", c.name, got, valid, c.want)
			}
		}
	}
}

// TestTextAndDropShadowColorsInAnyOrder checks that the text shadow and the
// drop shadow take their colour whatever order it comes in.
func TestTextAndDropShadowColorsInAnyOrder(t *testing.T) {
	cases := []struct {
		name     string
		property string
		props    []ApplyProp
		want     string
	}{
		{"text shadow", "text-shadow", []ApplyProp{TextShadow(value.Literal("0 1px 2px rgb(0 0 0 / 0.2)")), TextShadowColor(value.Hex("#0ea5e9"))}, "0 1px 2px #0ea5e9"},
		{"text shadow, no colour", "text-shadow", []ApplyProp{TextShadow(value.Literal("0 1px 2px rgb(0 0 0 / 0.2)"))}, "0 1px 2px rgb(0 0 0 / 0.2)"},
		{"drop shadow", "filter", []ApplyProp{DropShadow(value.Literal("0 1px 2px rgb(0 0 0 / 0.2), 0 0 4px red")), DropShadowColor(value.Hex("#10b981"))},
			"drop-shadow(0 1px 2px #10b981) drop-shadow(0 0 4px #10b981)"},
	}
	for _, c := range cases {
		for _, order := range everyOrder(c.props) {
			got, valid := computedValue(order, c.property)
			if !valid || got != c.want {
				t.Errorf("%s: %s resolves to %q (valid %v), want %q", c.name, c.property, got, valid, c.want)
			}
		}
	}
}

// TestShadowsWithoutATheme checks that an element styled before it has a
// theme, as element.Div(...).Style does, reads the shadow sizes through
// their variables instead of failing.
func TestShadowsWithoutATheme(t *testing.T) {
	declarations := ApplyStyle(nil, ShadowMd(), InsetShadowSm(), TextShadowMd(), DropShadowMd())[defaultVar]
	for property, want := range map[Prop]string{
		shadowLayerProp:      "var(--shadow-md)",
		insetShadowLayerProp: "var(--inset-shadow-sm)",
		textShadowProp:       "var(--text-shadow-md)",
		dropShadowFilterProp: "drop-shadow(var(--drop-shadow-md))",
	} {
		if got := declarations[property]; got != want {
			t.Errorf("%s without a theme = %q, want %q", property, got, want)
		}
	}
}
