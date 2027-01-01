package indicator

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// recipe is the indicator's default look. Apps can extend it.
//
// Each placement pins the indicator with insets and centres it on the corner
// or edge by translating it half its own size; in right-to-left text the
// horizontal half flips with the start and end sides.
var recipe = ui.NewRecipe("indicator",
	ui.RecipeBase(ui.RootStyle(styles.Absolute(), styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Z(1))),

	ui.RecipeVariant(keyPlacement, string(PlacementTopStart), ui.RootStyle(placed(top, start)...)),
	ui.RecipeVariant(keyPlacement, string(PlacementTopCenter), ui.RootStyle(placed(top, center)...)),
	ui.RecipeVariant(keyPlacement, string(PlacementTopEnd), ui.RootStyle(placed(top, end)...)),
	ui.RecipeVariant(keyPlacement, string(PlacementMiddleStart), ui.RootStyle(placed(middle, start)...)),
	ui.RecipeVariant(keyPlacement, string(PlacementMiddleCenter), ui.RootStyle(placed(middle, center)...)),
	ui.RecipeVariant(keyPlacement, string(PlacementMiddleEnd), ui.RootStyle(placed(middle, end)...)),
	ui.RecipeVariant(keyPlacement, string(PlacementBottomStart), ui.RootStyle(placed(bottom, start)...)),
	ui.RecipeVariant(keyPlacement, string(PlacementBottomCenter), ui.RootStyle(placed(bottom, center)...)),
	ui.RecipeVariant(keyPlacement, string(PlacementBottomEnd), ui.RootStyle(placed(bottom, end)...)),

	ui.RecipeDefault(keyPlacement, string(PlacementTopEnd)),
)
