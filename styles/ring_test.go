package styles

import (
	"testing"

	"github.com/raitucarp/gomix/value"
)

// wantBoxShadows is the box shadow every shadow, inset shadow, ring, inset
// ring and ring offset utility draws: all five, each none when not set.
const wantBoxShadows = "box-shadow:var(--inset-shadow, 0 0 #0000), var(--inset-ring-shadow, 0 0 #0000), var(--ring-offset-shadow, 0 0 #0000), var(--ring-shadow, 0 0 #0000), var(--shadow, 0 0 #0000)"

// TestRingsDrawABoxShadow checks that Ring, InsetRing and RingOffset each
// set their own shadow and draw all the box shadows, in their colours,
// taking a plain number as pixels.
func TestRingsDrawABoxShadow(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"Ring()", Ring(), ".c{--ring-shadow:0 0 0 calc(1px + var(--ring-offset-width, 0px)) var(--ring-color, currentcolor);" + wantBoxShadows + "}"},
		{"Ring(Number(2))", Ring(value.Number(2)), ".c{--ring-shadow:0 0 0 calc(2px + var(--ring-offset-width, 0px)) var(--ring-color, currentcolor);" + wantBoxShadows + "}"},
		{"Ring(Px(2))", Ring(value.Px(2)), ".c{--ring-shadow:0 0 0 calc(2px + var(--ring-offset-width, 0px)) var(--ring-color, currentcolor);" + wantBoxShadows + "}"},
		{"InsetRing()", InsetRing(), ".c{--inset-ring-shadow:inset 0 0 0 1px var(--inset-ring-color, currentcolor);" + wantBoxShadows + "}"},
		{"InsetRing(Number(2))", InsetRing(value.Number(2)), ".c{--inset-ring-shadow:inset 0 0 0 2px var(--inset-ring-color, currentcolor);" + wantBoxShadows + "}"},
		{"RingOffset(Number(2))", RingOffset(value.Number(2)),
			".c{--ring-offset-shadow:0 0 0 var(--ring-offset-width, 0px) var(--ring-offset-color, #fff);--ring-offset-width:2px;" + wantBoxShadows + "}"},
		{"RingOffset(Rem(0.25))", RingOffset(value.Rem(0.25)),
			".c{--ring-offset-shadow:0 0 0 var(--ring-offset-width, 0px) var(--ring-offset-color, #fff);--ring-offset-width:0.25rem;" + wantBoxShadows + "}"},
		{"RingColor(Hex)", RingColor(value.Hex("#0ea5e9")), ".c{--ring-color:#0ea5e9}"},
		{"RingSky(500)", RingSky(500), ".c{--ring-color:var(--color-sky-500)}"},
		{"InsetRingColor(Hex)", InsetRingColor(value.Hex("#0ea5e9")), ".c{--inset-ring-color:#0ea5e9}"},
		{"RingOffsetColor(Hex)", RingOffsetColor(value.Hex("#0ea5e9")), ".c{--ring-offset-color:#0ea5e9}"},
		{"RingOffsetWhite()", RingOffsetWhite(), ".c{--ring-offset-color:var(--color-white)}"},
		{"RingOffsetSky(500)", RingOffsetSky(500), ".c{--ring-offset-color:var(--color-sky-500)}"},
		{"RingOffsetSkyAlpha(7)", RingOffsetSkyAlpha(7), ".c{--ring-offset-color:var(--color-sky-alpha-7)}"},
		{"RingOffsetSlateDark(2)", RingOffsetSlateDark(2), ".c{--ring-offset-color:var(--color-slate-dark-2)}"},
		{"RingOffsetGrayDarkAlpha(3)", RingOffsetGrayDarkAlpha(3), ".c{--ring-offset-color:var(--color-gray-dark-alpha-3)}"},
		{"RingOffsetBlackAlpha(5)", RingOffsetBlackAlpha(5), ".c{--ring-offset-color:var(--color-black-alpha-5)}"},
		{"RingOffsetWhiteAlpha(5)", RingOffsetWhiteAlpha(5), ".c{--ring-offset-color:var(--color-white-alpha-5)}"},
		{"RingOffsetEmerald(500)", RingOffsetEmerald(500), ".c{--ring-offset-color:var(--color-emerald-500)}"},
		{"RingOffsetTaupe(950)", RingOffsetTaupe(950), ".c{--ring-offset-color:var(--color-taupe-950)}"},
		{"RingOffsetBlack()", RingOffsetBlack(), ".c{--ring-offset-color:var(--color-black)}"},
		{"RingOffsetTransparent()", RingOffsetTransparent(), ".c{--ring-offset-color:transparent}"},
		{"RingOffsetCurrent()", RingOffsetCurrent(), ".c{--ring-offset-color:currentColor}"},
		{"RingOffsetInherit()", RingOffsetInherit(), ".c{--ring-offset-color:inherit}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}
