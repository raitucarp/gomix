package theme

import (
	"fmt"
	"strings"
	"testing"
)

// tailwindScales are the Tailwind CSS palettes Radix Colors has no match for.
var tailwindScales = []string{"emerald", "fuchsia", "rose", "zinc", "neutral", "stone", "mist", "taupe"}

var tailwindSteps = []int{50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}

// TestTailwindColorsAreComplete checks that every Tailwind scale has all
// eleven steps, each defined exactly once, and that the default theme has
// them.
func TestTailwindColorsAreComplete(t *testing.T) {
	css := CreateTheme("tailwind", TailwindColors()).RawCSS()
	defaultCSS := Default.RawCSS()
	for _, scale := range tailwindScales {
		for _, step := range tailwindSteps {
			name := fmt.Sprintf("--color-%s-%d:", scale, step)
			if count := strings.Count(css, name); count != 1 {
				t.Errorf("%s declared %d times", strings.TrimSuffix(name, ":"), count)
			}
			if !strings.Contains(defaultCSS, name) {
				t.Errorf("default theme lacks %s", strings.TrimSuffix(name, ":"))
			}
		}
	}
}

// TestTailwindColorsKeepTailwindValues checks a few steps against the values
// Tailwind CSS v4 publishes.
func TestTailwindColorsKeepTailwindValues(t *testing.T) {
	css := CreateTheme("tailwind", TailwindColors()).RawCSS()
	for _, want := range []string{
		"--color-emerald-500:oklch(69.6% 0.17 162.48)",
		"--color-fuchsia-950:oklch(29.3% 0.136 325.661)",
		"--color-rose-50:oklch(96.9% 0.015 12.422)",
		"--color-zinc-900:oklch(21% 0.006 285.885)",
		"--color-neutral-500:oklch(55.6% 0 none)",
		"--color-stone-200:oklch(92.3% 0.003 48.717)",
		"--color-mist-700:oklch(37.8% 0.015 216)",
		"--color-taupe-400:oklch(71.4% 0.014 41.2)",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("want %q", want)
		}
	}
}
