package center

// recipe is the center's default look. Apps can extend it.
var recipe = NewRecipe("center",
	RecipeBase(RootStyle(Flex(), ItemsCenter(), JustifyCenter())),
	RecipeVariant(keyInline, "true", RootStyle(InlineFlex())),
)
