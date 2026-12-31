package chat

// composerRecipe is the composer's default look. Apps can extend it.
var composerRecipe = NewRecipe("chat-composer",
	RecipeBase(
		RootStyle(Flex(), ItemsEnd(), Gap(2), FlexNone(), Px(4), Py(3), BorderT(), BorderColor(TokenEdge)),
		PartStyle(partActions, Flex(), ItemsCenter(), Gap(1)),
		PartStyle(partInput, Grow(), MinW(0)),
	),
	RecipeVariant(KeySize, string(SizeSm)),
	RecipeVariant(KeySize, string(SizeMd)),
	RecipeVariant(KeySize, string(SizeLg)),
	RecipeDefault(KeySize, string(SizeMd)),

	RecipeStylesheet(composerStylesheet),
)
