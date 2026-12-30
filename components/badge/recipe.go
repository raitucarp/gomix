package badge

// recipe is the badge's default look. Apps can extend it.
var recipe = NewRecipe("badge",
	RecipeBase(
		RootStyle(
			InlineFlex(), ItemsCenter(), Gap(1), RoundedSm(),
			FontMedium(), WhitespaceNowrap(), SelectNone(),
			Border(), BorderTransparent(),
			TabularNums(),
		),
	),

	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk)),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(BorderColor(TokenPaletteEdge), TextColor(TokenPaletteInk)),
	),
	RecipeVariant(KeyVariant, string(Surface),
		RootStyle(BgColor(TokenPaletteSurfaceSoft), BorderColor(TokenPaletteSurfaceTint), TextColor(TokenPaletteInk)),
	),
	RecipeVariant(KeyVariant, string(Plain),
		RootStyle(TextColor(TokenPaletteInk)),
	),

	RecipeVariant(KeySize, string(SizeXs),
		RootStyle(TextXs(), Px(1), MinH(4), Leading(4)),
	),
	RecipeVariant(KeySize, string(SizeSm),
		RootStyle(TextXs(), PxBy(Rem(0.375)), MinH(5)),
	),
	RecipeVariant(KeySize, string(SizeMd),
		RootStyle(TextSm(), Px(2), MinH(6)),
	),
	RecipeVariant(KeySize, string(SizeLg),
		RootStyle(TextSm(), PxBy(Rem(0.625)), MinH(7)),
	),

	RecipeDefault(KeyVariant, string(Subtle)),
	RecipeDefault(KeySize, string(SizeSm)),
)
