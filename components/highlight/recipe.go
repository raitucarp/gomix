package highlight

// recipe is the look of the matches; the text around them is left as it
// is.
var recipe = NewRecipe("highlight",
	RecipeBase(
		PartStyle(partMatch, RoundedXs(), PxBy(Literal("0.125em")), BoxDecorationClone()),
	),

	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partMatch, BgColor(TokenPaletteMuted), TextInherit()),
	),
	RecipeVariant(KeyVariant, string(Solid),
		PartStyle(partMatch, BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast)),
	),
	RecipeVariant(KeyVariant, string(TextOnly),
		PartStyle(partMatch, BgTransparent(), TextColor(TokenPaletteFg), FontSemibold(), Px(0)),
	),
	RecipeVariant(KeyVariant, string(Plain),
		PartStyle(partMatch, BgTransparent(), TextInherit(), Px(0)),
	),

	RecipeDefault(KeyVariant, string(Subtle)),
)
