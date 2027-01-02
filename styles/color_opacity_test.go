package styles

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/value"
)

// faded is a colour mixed with transparent by amount, as Tailwind CSS v4
// writes a colour with an opacity modifier.
func faded(color string, amount string) string {
	return "color-mix(in oklab, " + color + " " + amount + ", transparent)"
}

// TestOpacityFadesEveryColourUtility checks the CSS of the colour
// utilities faded by Opacity against the CSS Tailwind CSS v4 writes for
// the same utility with an opacity modifier, such as bg-sky-500/50.
func TestOpacityFadesEveryColourUtility(t *testing.T) {
	sky := "var(--color-sky-500)"
	cases := []struct {
		name string
		prop ApplyProp
		want string
	}{
		{"BgSky(500).Opacity(50)", BgSky(500).Opacity(50), ".c{background-color:" + faded(sky, "50%") + "}"},
		{"BgColor(Hex).Opacity(50)", BgColor(value.Hex("#0ea5e9")).Opacity(50), ".c{background-color:" + faded("#0ea5e9", "50%") + "}"},
		{"BgEmerald(500).Opacity(10)", BgEmerald(500).Opacity(10), ".c{background-color:" + faded("var(--color-emerald-500)", "10%") + "}"},
		{"BgSkyAlpha(7).Opacity(50)", BgSkyAlpha(7).Opacity(50), ".c{background-color:" + faded("var(--color-sky-alpha-7)", "50%") + "}"},
		{"TextBlack().Opacity(75)", TextBlack().Opacity(75), ".c{color:" + faded("var(--color-black)", "75%") + "}"},
		{"TextCurrent().Opacity(60)", TextCurrent().Opacity(60), ".c{color:" + faded("currentColor", "60%") + "}"},
		{"BorderRose(300).Opacity(50)", BorderRose(300).Opacity(50), ".c{border-color:" + faded("var(--color-rose-300)", "50%") + "}"},
		{"BorderXZinc(200).Opacity(50)", BorderXZinc(200).Opacity(50), ".c{border-inline-color:" + faded("var(--color-zinc-200)", "50%") + "}"},
		{"DivideNeutral(200).Opacity(50)", DivideNeutral(200).Opacity(50), ":where(.c > :not(:last-child)){border-color:" + faded("var(--color-neutral-200)", "50%") + "}"},
		{"OutlineTaupe(500).Opacity(50)", OutlineTaupe(500).Opacity(50), ".c{outline-color:" + faded("var(--color-taupe-500)", "50%") + "}"},
		{"AccentEmerald(600).Opacity(50)", AccentEmerald(600).Opacity(50), ".c{accent-color:" + faded("var(--color-emerald-600)", "50%") + "}"},
		{"CaretFuchsia(600).Opacity(50)", CaretFuchsia(600).Opacity(50), ".c{caret-color:" + faded("var(--color-fuchsia-600)", "50%") + "}"},
		{"DecorRose(600).Opacity(50)", DecorRose(600).Opacity(50), ".c{text-decoration-color:" + faded("var(--color-rose-600)", "50%") + "}"},
		{"FillZinc(800).Opacity(50)", FillZinc(800).Opacity(50), ".c{fill:" + faded("var(--color-zinc-800)", "50%") + "}"},
		{"StrokeNeutral(800).Opacity(50)", StrokeNeutral(800).Opacity(50), ".c{stroke:" + faded("var(--color-neutral-800)", "50%") + "}"},
		{"ShadowSky(500).Opacity(50)", ShadowSky(500).Opacity(50), ".c{--shadow-color:" + faded(sky, "50%") + "}"},
		{"InsetShadowRed(500).Opacity(40)", InsetShadowRed(500).Opacity(40), ".c{--inset-shadow-color:" + faded("var(--color-red-500)", "40%") + "}"},
		{"RingSky(500).Opacity(25)", RingSky(500).Opacity(25), ".c{--ring-color:" + faded(sky, "25%") + "}"},
		{"InsetRingColor(Hex).Opacity(30)", InsetRingColor(value.Hex("#10b981")).Opacity(30), ".c{--inset-ring-color:" + faded("#10b981", "30%") + "}"},
		{"RingOffsetSky(500).Opacity(50)", RingOffsetSky(500).Opacity(50), ".c{--ring-offset-color:" + faded(sky, "50%") + "}"},
		{"TextShadowSky(500).Opacity(50)", TextShadowSky(500).Opacity(50), ".c{--text-shadow-color:" + faded(sky, "50%") + "}"},
		{"DropShadowSky(500).Opacity(50)", DropShadowSky(500).Opacity(50), ".c{--drop-shadow-color:" + faded(sky, "50%") + "}"},
		{"FromSky(500).Opacity(50)", FromSky(500).Opacity(50), ".c{--gradient-from:" + faded(sky, "50%") + ";--gradient-stops:" + wantTwoStops + "}"},
		{"ViaSky(500).Opacity(50)", ViaSky(500).Opacity(50), ".c{--gradient-stops:var(--gradient-via-stops);--gradient-via:" + faded(sky, "50%") + ";--gradient-via-stops:" + wantThreeStops + "}"},
		{"ToSky(500).Opacity(50)", ToSky(500).Opacity(50), ".c{--gradient-stops:" + wantTwoStops + ";--gradient-to:" + faded(sky, "50%") + "}"},
		{"MaskLinearFromBlue(500).Opacity(50)", MaskLinearFromBlue(500).Opacity(50),
			".c{--mask-linear:" + wantMaskLinear + ";--mask-linear-from-color:" + faded("var(--color-blue-500)", "50%") + ";" + wantMaskImage + "}"},
		{"ScrollbarThumbGray(9).Opacity(50)", ScrollbarThumbGray(9).Opacity(50),
			".c{--scrollbar-thumb:" + faded("var(--color-gray-9)", "50%") + ";scrollbar-color:var(--scrollbar-thumb, currentColor) var(--scrollbar-track, transparent)}"},
		{"BgSky(500).OpacityBy(Percent(37.5))", BgSky(500).OpacityBy(value.Percent(37.5)), ".c{background-color:" + faded(sky, "37.5%") + "}"},
		{"BgSky(500).OpacityBy(Property)", BgSky(500).OpacityBy(value.Property("card-alpha")), ".c{background-color:" + faded(sky, "var(--card-alpha)") + "}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); css != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, css, c.want)
		}
	}
}

// TestOpacityLeavesWhatIsNoColour checks that Opacity changes nothing a
// colour cannot be mixed from: a keyword that takes a value from elsewhere
// or stands for no colour, and a utility that sets no colour.
func TestOpacityLeavesWhatIsNoColour(t *testing.T) {
	for name, pair := range map[string][2]ApplyProp{
		"BgInherit()":   {BgInherit().Opacity(50), BgInherit()},
		"FillNone()":    {FillNone().Opacity(50), FillNone()},
		"Ring()":        {Ring().Opacity(50), Ring()},
		"ShadowSm()":    {ShadowSm().Opacity(50), ShadowSm()},
		"Opacity(0.5)":  {Opacity(value.Number(0.5)).Opacity(50), Opacity(value.Number(0.5))},
		"FromPercent()": {From(value.Percent(10)).Opacity(50), From(value.Percent(10))},
	} {
		if got, want := renderCSS(t, ".c", pair[0]), renderCSS(t, ".c", pair[1]); got != want {
			t.Errorf("%s.Opacity(50):\n got %s\nwant %s", name, got, want)
		}
	}
}

// TestOpacityFadesTheColoursOfAVariant checks that a variant faded by
// Opacity fades the colours of its utilities, as each utility faded inside
// the variant does.
func TestOpacityFadesTheColoursOfAVariant(t *testing.T) {
	got := renderCSS(t, ".c", Hover(BgSky(500), Dark(TextBlack())).Opacity(50))
	want := renderCSS(t, ".c", Hover(BgSky(500).Opacity(50), Dark(TextBlack().Opacity(50))))
	if got != want {
		t.Errorf("Hover(...).Opacity(50):\n got %s\nwant %s", got, want)
	}
}

// TestFadedColoursCombineInAnyOrder resolves the shadows, the rings and a
// gradient of an element the way a browser substitutes its variables, and
// checks that a faded colour takes its place whatever order the utilities
// come in.
func TestFadedColoursCombineInAnyOrder(t *testing.T) {
	none := "0 0 #0000"
	sky := "#0ea5e9"
	cases := []struct {
		name     string
		property string
		props    []ApplyProp
		want     string
	}{
		{"shadow colour", "box-shadow", []ApplyProp{Shadow(value.Literal("0 1px 3px rgb(0 0 0 / 0.1)")), ShadowColor(value.Hex(sky)).Opacity(50)},
			none + ", " + none + ", " + none + ", " + none + ", 0 1px 3px " + faded(sky, "50%")},
		{"ring and ring offset colours", "box-shadow", []ApplyProp{Ring(value.Number(2)), RingColor(value.Hex(sky)).Opacity(25), RingOffset(value.Number(2)), RingOffsetColor(value.Hex("#111")).Opacity(50)},
			none + ", " + none + ", 0 0 0 2px " + faded("#111", "50%") + ", 0 0 0 calc(2px + 2px) " + faded(sky, "25%") + ", " + none},
		{"text shadow colour", "text-shadow", []ApplyProp{TextShadow(value.Literal("0 1px 2px black")), TextShadowColor(value.Hex(sky)).Opacity(50)},
			"0 1px 2px " + faded(sky, "50%")},
		{"gradient stops", "--gradient-stops", []ApplyProp{From(value.Hex(sky)).Opacity(50), To(value.Hex("#10b981"))},
			"in oklab, " + faded(sky, "50%") + " 0%, #10b981 100%"},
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

// TestFadedUtilitiesProduceValidCSS fades every utility listed in
// utilities_test.go and checks the CSS, so no colour utility is faded into
// an invalid declaration.
func TestFadedUtilitiesProduceValidCSS(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(utilities)) {
		out, panicked := renderWithoutPanic(t, utilities[name].Opacity(50))
		if panicked != nil {
			t.Errorf("%s.Opacity(50): panics: %v", name, panicked)
			continue
		}
		for _, problem := range cssProblems(out) {
			if strings.Contains(name, "(value.") && strings.HasPrefix(problem, "not a keyword") {
				continue
			}
			t.Errorf("%s.Opacity(50): %s\n%s", name, problem, out)
		}
	}
}
