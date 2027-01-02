package components

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// colourMeaning are the styles with which a recipe paints a part whose
// colour is what it shows: a dot or swatch in the text colour, an SVG
// stroke, or the filled range of a control. Forced-colours mode would
// repaint each in the background or text colour and the value would vanish.
var colourMeaning = []string{"BgCurrent()", "StrokeColor(", "PartStyle(partRange,"}

// TestRecipesKeepTheirValuesInForcedColours makes every recipe that paints
// meaning in colour say how the part looks in forced-colours mode.
func TestRecipesKeepTheirValuesInForcedColours(t *testing.T) {
	recipes, err := filepath.Glob("*/recipe.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range recipes {
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, style := range colourMeaning {
			if strings.Contains(string(source), style) && !strings.Contains(string(source), "ForcedColors") {
				t.Errorf("%s paints with %s but has no forced-colours style (ui.ForcedColorsKeep)", path, style)
			}
		}
	}
}
