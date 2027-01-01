package list

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the list's default look: markers in the palette's text colour,
// and room between items.
var recipe = ui.NewRecipe("list", recipeOptions()...)

// recipeOptions builds the recipe: the base styles, then one variant per
// marker style.
func recipeOptions() []ui.RecipeOption {
	options := []ui.RecipeOption{
		ui.RecipeBase(
			ui.RootStyle(styles.M(0), styles.Ps(6), styles.In(styles.SelectorParam("li"), styles.Mt(2))),
			ui.PartStyle(partItem,
				styles.Marker(styles.TextColor(ui.TokenPaletteInk)),
				styles.Not(styles.SelectorParam(":first-child"), styles.Mt(2)),
				styles.Has(styles.SelectorParam("> .gomix-list__indicator"), styles.Flex(), styles.ItemsStart(), styles.Gap(2), styles.ListNone()),
			),
			ui.PartStyle(partIndicator,
				styles.InlineFlex(), styles.FlexNone(), styles.ItemsCenter(), styles.HValueBy(value.Literal("1lh")),
				styles.TextColor(ui.TokenPaletteInk),
			),
		),
		ui.RecipeVariant(keyMarker, string(MarkerNone), ui.RootStyle(styles.ListNone(), styles.Ps(0))),
	}
	for _, marker := range markerStyles {
		options = append(options, ui.RecipeVariant(keyMarker, string(marker), ui.RootStyle(styles.List(value.Literal(string(marker))))))
	}
	return options
}
