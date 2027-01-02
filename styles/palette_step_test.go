package styles

import (
	"strings"
	"testing"
)

// TestTailwindPalettesInEveryColourFamily checks the CSS of the Tailwind
// palettes in each colour family.
func TestTailwindPalettesInEveryColourFamily(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"TextEmerald(500)", TextEmerald(500), ".c{color:var(--color-emerald-500)}"},
		{"BgFuchsia(50)", BgFuchsia(50), ".c{background-color:var(--color-fuchsia-50)}"},
		{"BorderRose(300)", BorderRose(300), ".c{border-color:var(--color-rose-300)}"},
		{"BorderXZinc(200)", BorderXZinc(200), ".c{border-inline-color:var(--color-zinc-200)}"},
		{"BorderYNeutral(200)", BorderYNeutral(200), ".c{border-block-color:var(--color-neutral-200)}"},
		{"BorderStartStone(400)", BorderStartStone(400), ".c{border-inline-start-color:var(--color-stone-400)}"},
		{"BorderEndMist(400)", BorderEndMist(400), ".c{border-inline-end-color:var(--color-mist-400)}"},
		{"BorderTopTaupe(100)", BorderTopTaupe(100), ".c{border-top-color:var(--color-taupe-100)}"},
		{"BorderRightEmerald(100)", BorderRightEmerald(100), ".c{border-right-color:var(--color-emerald-100)}"},
		{"BorderBottomRose(100)", BorderBottomRose(100), ".c{border-bottom-color:var(--color-rose-100)}"},
		{"BorderLeftZinc(100)", BorderLeftZinc(100), ".c{border-left-color:var(--color-zinc-100)}"},
		{"BorderBlockStartStone(600)", BorderBlockStartStone(600), ".c{border-block-start-color:var(--color-stone-600)}"},
		{"BorderBlockEndMist(600)", BorderBlockEndMist(600), ".c{border-block-end-color:var(--color-mist-600)}"},
		{"DivideNeutral(200)", DivideNeutral(200), ":where(.c > :not(:last-child)){border-color:var(--color-neutral-200)}"},
		{"OutlineTaupe(500)", OutlineTaupe(500), ".c{outline-color:var(--color-taupe-500)}"},
		{"ShadowEmerald(950)", ShadowEmerald(950), ".c{--shadow-color:var(--color-emerald-950)}"},
		{"InsetShadowRose(950)", InsetShadowRose(950), ".c{--inset-shadow-color:var(--color-rose-950)}"},
		{"RingZinc(700)", RingZinc(700), ".c{--ring-color:var(--color-zinc-700)}"},
		{"InsetRingStone(700)", InsetRingStone(700), ".c{--inset-ring-color:var(--color-stone-700)}"},
		{"RingOffsetNeutral(100)", RingOffsetNeutral(100), ".c{--ring-offset-color:var(--color-neutral-100)}"},
		{"TextShadowMist(900)", TextShadowMist(900), ".c{--text-shadow-color:var(--color-mist-900)}"},
		{"DropShadowTaupe(900)", DropShadowTaupe(900), ".c{--drop-shadow-color:var(--color-taupe-900)}"},
		{"AccentEmerald(600)", AccentEmerald(600), ".c{accent-color:var(--color-emerald-600)}"},
		{"CaretFuchsia(600)", CaretFuchsia(600), ".c{caret-color:var(--color-fuchsia-600)}"},
		{"DecorRose(600)", DecorRose(600), ".c{text-decoration-color:var(--color-rose-600)}"},
		{"FillZinc(800)", FillZinc(800), ".c{fill:var(--color-zinc-800)}"},
		{"StrokeNeutral(800)", StrokeNeutral(800), ".c{stroke:var(--color-neutral-800)}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}

// TestTailwindPalettesNameTheirSteps checks every palette of one family
// against the theme's variable names.
func TestTailwindPalettesNameTheirSteps(t *testing.T) {
	for name, make := range map[string]func(int) ApplyProp{
		"emerald": BgEmerald, "fuchsia": BgFuchsia, "rose": BgRose, "zinc": BgZinc,
		"neutral": BgNeutral, "stone": BgStone, "mist": BgMist, "taupe": BgTaupe,
	} {
		want := "var(--color-" + name + "-950)"
		if css := renderCSS(t, ".c", make(950)); !strings.Contains(css, want) {
			t.Errorf("%s: want %q in %s", name, want, css)
		}
	}
}

// TestMaskStopsTakeAPaletteStep checks that the mask gradients take a step
// of a colour scale as their colour stop, in the place of black at the
// start or of transparent at the end.
func TestMaskStopsTakeAPaletteStep(t *testing.T) {
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"MaskLinearFromBlue(500)", MaskLinearFromBlue(500),
			".c{--mask-linear:" + wantMaskLinear + ";--mask-linear-from-color:var(--color-blue-500);" + wantMaskImage + "}"},
		{"MaskLinearToEmerald(300)", MaskLinearToEmerald(300),
			".c{--mask-linear:" + wantMaskLinear + ";--mask-linear-to-color:var(--color-emerald-300);" + wantMaskImage + "}"},
		{"MaskTopFromSkyAlpha(700)", MaskTopFromSkyAlpha(700),
			".c{--mask-top:" + wantMaskTop + ";--mask-top-from-color:var(--color-sky-alpha-700);" + wantMaskImage + "}"},
		{"MaskYToBlackAlpha(500)", MaskYToBlackAlpha(500),
			".c{--mask-bottom:" + wantMaskBottom + ";--mask-bottom-to-color:var(--color-black-alpha-500);--mask-top:" + wantMaskTop + ";--mask-top-to-color:var(--color-black-alpha-500);" + wantMaskImage + "}"},
		{"MaskRadialFromZinc(900)", MaskRadialFromZinc(900),
			".c{--mask-radial:" + wantMaskRadial + ";--mask-radial-from-color:var(--color-zinc-900);" + wantMaskImage + "}"},
		{"MaskConicToWhiteAlpha(200)", MaskConicToWhiteAlpha(200),
			".c{--mask-conic:" + wantMaskConic + ";--mask-conic-to-color:var(--color-white-alpha-200);" + wantMaskImage + "}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}
