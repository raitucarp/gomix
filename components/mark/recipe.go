package mark

// recipe is the mark's default look.
var recipe = NewRecipe("mark",
	RecipeBase(
		RootStyle(RoundedXs(), PxBy(Literal("0.125em")), BoxDecorationClone()),
	),

	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(BgColor(TokenPaletteMuted), TextInherit()),
	),
	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast)),
	),
	RecipeVariant(KeyVariant, string(TextOnly),
		RootStyle(BgTransparent(), TextColor(TokenPaletteFg), FontSemibold(), Px(0)),
	),
	RecipeVariant(KeyVariant, string(Plain),
		RootStyle(BgTransparent(), TextInherit(), Px(0)),
	),

	RecipeDefault(KeyVariant, string(Subtle)),
)
