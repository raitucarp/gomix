package components

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// physicalUtility finds a style utility that sets a left or right
// property for which CSS has a logical one: margins, paddings, insets,
// borders, corner radii, text alignment, floats and scroll margins.
var physicalUtility = regexp.MustCompile(`styles\.(Neg)?(Left|Right|Ml|Mr|Pl|Pr|BorderL|BorderR|BorderLeft[A-Z]\w*|BorderRight[A-Z]\w*|RoundedL|RoundedR|RoundedTl|RoundedTr|RoundedBl|RoundedBr|TextLeft|TextRight|FloatLeft|FloatRight|ClearLeft|ClearRight|ScrollMl|ScrollMr|ScrollPl|ScrollPr)(Auto|By|Px|Full|Fraction|Xs|Sm|Md|Lg|Xl|2xl|3xl|4Xl|None|Color)?[(\[]`)

// physicalProperty finds the same properties written in a stylesheet.
var physicalProperty = regexp.MustCompile(`(?m)(^|[\s;{])((margin|padding|border|scroll-margin|scroll-padding)-(left|right)[\w-]*|left|right|border-(top|bottom)-(left|right)-radius)\s*:|text-align\s*:\s*(left|right)|float\s*:\s*(left|right)`)

// physicalMarker excuses a line, or the line after a comment, that means
// a physical side on purpose: the side of a placement, or a position a
// script measures from the left edge.
const physicalMarker = "physical:"

// TestComponentsUseLogicalProperties keeps every component laid out by the
// writing direction, so it mirrors in Arabic, Hebrew, Persian and Urdu:
// inline start and end, never left and right where a logical property
// exists.
func TestComponentsUseLogicalProperties(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		var pattern *regexp.Regexp
		switch {
		case filepath.Dir(path) == "." || strings.HasSuffix(path, "_test.go") || filepath.Base(path) == "shortcuts.go":
			// The package's own files wrap every utility for apps; the
			// components are in its folders.
			return nil
		case strings.HasSuffix(path, ".go"):
			pattern = physicalUtility
		case strings.HasSuffix(path, ".css"):
			pattern = physicalProperty
		default:
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := strings.Split(string(source), "\n")
		for number, line := range lines {
			excused := strings.Contains(line, physicalMarker) || number > 0 && strings.Contains(lines[number-1], physicalMarker)
			if match := pattern.FindString(line); match != "" && !excused {
				t.Errorf("%s:%d uses the physical %q; use the logical start or end, or mark a deliberate side with a %q comment", path, number+1, strings.TrimSpace(match), physicalMarker)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
