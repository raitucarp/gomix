package ui

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
)

var forcedRecipe = NewRecipe("test-forced", RecipeBase(RootStyle()))

// Every recipe a page uses brings its forced-colours rules, in the
// accessibility layer after its own rules.
func TestPageStylesKeepRecipesUsableInForcedColours(t *testing.T) {
	root := element.Button().Element()
	forcedRecipe.Part(root, RootPart)
	out := pageStyles(theme.Default, root.GetNode())

	assertValidCSS(t, components.LayerOrder+out)
	assertOrder(t, out,
		"@layer gomix.accessibility{",
		"@media (forced-colors: active)",
		`[data-scope="test-forced"]:is(button,`,
		"outline-color:ButtonText",
	)
	for _, want := range []string{
		`[data-scope="test-forced"]:focus-visible`,
		"outline-color:Highlight",
		`[data-scope="test-forced"]:has(> input:focus-visible)`,
		"[aria-selected=true]",
		"[data-state=checked]",
		"[aria-pressed=true]",
		"forced-color-adjust:none",
		"background-color:Highlight",
		"color:HighlightText",
		"color:GrayText",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("forced-colours rules lack %s:\n%s", want, out)
		}
	}
}

// The accessibility layer comes after the recipes, so its rules win.
func TestAccessibilityLayerFollowsTheRecipes(t *testing.T) {
	recipes := strings.Index(components.LayerOrder, components.LayerRecipes)
	accessibility := strings.Index(components.LayerOrder, components.LayerAccessibility)
	if recipes < 0 || accessibility < recipes {
		t.Errorf("layer order %q puts the accessibility layer before the recipes", components.LayerOrder)
	}
}
