package wrap

// recipe is the wrap's default look. Apps can extend it.
var recipe = NewRecipe("wrap",
	RecipeBase(
		RootStyle(Flex(), FlexWrap(), Gap(2)),
		PartStyle(partItem, Flex(), ItemsStart()),
	),

	RecipeVariant(keyAlign, string(AlignStart), RootStyle(ItemsStart())),
	RecipeVariant(keyAlign, string(AlignCenter), RootStyle(ItemsCenter())),
	RecipeVariant(keyAlign, string(AlignEnd), RootStyle(ItemsEnd())),
	RecipeVariant(keyAlign, string(AlignStretch), RootStyle(ItemsStretch())),
	RecipeVariant(keyAlign, string(AlignBaseline), RootStyle(ItemsBaseline())),

	RecipeVariant(keyJustify, string(Start), RootStyle(JustifyStart())),
	RecipeVariant(keyJustify, string(Center), RootStyle(JustifyCenter())),
	RecipeVariant(keyJustify, string(End), RootStyle(JustifyEnd())),
	RecipeVariant(keyJustify, string(Between), RootStyle(JustifyBetween())),
	RecipeVariant(keyJustify, string(Around), RootStyle(JustifyAround())),
	RecipeVariant(keyJustify, string(Evenly), RootStyle(JustifyEvenly())),
)
