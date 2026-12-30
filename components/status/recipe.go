package status

// recipe is the status's default look. Apps can extend it.
var recipe = NewRecipe("status",
	RecipeBase(
		RootStyle(InlineFlex(), ItemsCenter(), TextColor(TokenInk)),
		PartStyle(partIndicator, FlexNone(), Rounded(Literal("9999px")), BgColor(TokenPaletteFill)),
	),

	RecipeVariant(KeySize, string(SizeSm), RootStyle(GapBy(Rem(0.375)), TextXs()), PartStyle(partIndicator, W(2), H(2))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(Gap(2), TextSm()), PartStyle(partIndicator, WBy(Rem(0.625)), HValueBy(Rem(0.625)))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(Gap(2), TextBase()), PartStyle(partIndicator, W(3), H(3))),

	RecipeDefault(KeySize, string(SizeMd)),
)
