package mark

// recipe is the mark's default look.
var recipe = NewRecipe("mark",
	RecipeBase(
		RootStyle(RoundedXs(), PxBy(Literal("0.125em")), BoxDecorationClone()),
	),

	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(BgColor(TokenPaletteSurfaceTint), TextInherit()),
	),
	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
	),
	RecipeVariant(KeyVariant, string(TextOnly),
		RootStyle(BgTransparent(), TextColor(TokenPaletteInk), FontSemibold(), Px(0)),
	),
	RecipeVariant(KeyVariant, string(Plain),
		RootStyle(BgTransparent(), TextInherit(), Px(0)),
	),

	RecipeDefault(KeyVariant, string(Subtle)),
)
