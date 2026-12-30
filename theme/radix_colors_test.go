package theme

import (
	"fmt"
	"strings"
	"testing"
)

// radixScales are the 31 colour scales of Radix Colors.
var radixScales = []string{
	"gray", "mauve", "slate", "sage", "olive", "sand",
	"tomato", "red", "ruby", "crimson", "pink", "plum", "purple", "violet",
	"iris", "indigo", "blue", "cyan", "teal", "jade", "green", "grass",
	"bronze", "gold", "brown", "orange", "amber", "yellow", "lime", "mint", "sky",
}

var radixSteps = []int{25, 50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}

// TestRadixColorsAreComplete checks that every scale has all twelve steps
// in all four forms, each defined exactly once: a block pasted under the
// wrong name overwrites one form and leaves another missing.
func TestRadixColorsAreComplete(t *testing.T) {
	declared := map[string]int{}

	css := CreateTheme("radix", RadixColors()).RawCSS()
	for _, scale := range radixScales {
		for _, form := range []string{"", "-alpha", "-dark", "-dark-alpha"} {
			for _, step := range radixSteps {
				name := fmt.Sprintf("--color-%s%s-%d:", scale, form, step)
				declared[name] = strings.Count(css, name)
			}
		}
	}
	for _, overlay := range []string{"black", "white"} {
		for _, step := range radixSteps {
			name := fmt.Sprintf("--color-%s-alpha-%d:", overlay, step)
			declared[name] = strings.Count(css, name)
		}
	}
	for name, count := range declared {
		if count != 1 {
			t.Errorf("%s declared %d times", strings.TrimSuffix(name, ":"), count)
		}
	}
}
