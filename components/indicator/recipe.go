package indicator

// recipe is the indicator's default look. Apps can extend it.
//
// Each placement pins the indicator with insets and centres it on the corner
// or edge by translating it half its own size; in right-to-left text the
// horizontal half flips with the start and end sides.
var recipe = NewRecipe("indicator",
	RecipeBase(RootStyle(Absolute(), InlineFlex(), ItemsCenter(), JustifyCenter(), Z(1))),

	RecipeVariant(keyPlacement, string(PlacementTopStart), RootStyle(placed(top, start)...)),
	RecipeVariant(keyPlacement, string(PlacementTopCenter), RootStyle(placed(top, center)...)),
	RecipeVariant(keyPlacement, string(PlacementTopEnd), RootStyle(placed(top, end)...)),
	RecipeVariant(keyPlacement, string(PlacementMiddleStart), RootStyle(placed(middle, start)...)),
	RecipeVariant(keyPlacement, string(PlacementMiddleCenter), RootStyle(placed(middle, center)...)),
	RecipeVariant(keyPlacement, string(PlacementMiddleEnd), RootStyle(placed(middle, end)...)),
	RecipeVariant(keyPlacement, string(PlacementBottomStart), RootStyle(placed(bottom, start)...)),
	RecipeVariant(keyPlacement, string(PlacementBottomCenter), RootStyle(placed(bottom, center)...)),
	RecipeVariant(keyPlacement, string(PlacementBottomEnd), RootStyle(placed(bottom, end)...)),

	RecipeDefault(keyPlacement, string(PlacementTopEnd)),
)
