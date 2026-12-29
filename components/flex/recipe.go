package flex

// recipe is the flex's default look. Apps can extend it.
var recipe = NewRecipe("flex",
	RecipeBase(RootStyle(Flex())),

	RecipeVariant(keyDirection, string(DirectionRow), RootStyle(FlexRow())),
	RecipeVariant(keyDirection, string(DirectionColumn), RootStyle(FlexCol())),
	RecipeVariant(keyDirection, string(DirectionRowReverse), RootStyle(FlexRowReverse())),
	RecipeVariant(keyDirection, string(DirectionColumnReverse), RootStyle(FlexColReverse())),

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

	RecipeVariant(keyWrap, "wrap", RootStyle(FlexWrap())),
	RecipeVariant(keyWrap, "wrap-reverse", RootStyle(FlexWrapReverse())),

	RecipeVariant(keyInline, "true", RootStyle(InlineFlex())),
)
