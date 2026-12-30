package guide

// calloutRecipe is the callout's default look. Its colours are palette
// tokens, so one recipe serves every palette in light and dark mode.
var calloutRecipe = NewRecipe("guide-callout",
	RecipeBase(
		RootStyle(CssFlex(), ItemsStart(), Gap(3), RoundedLg(), TextColor(TokenFg)),
		PartStyle(calloutIcon, FlexNone(), TextColor(TokenPaletteFg)),
		PartStyle(calloutTitle, FontSemibold()),
		PartStyle(calloutBody, TextColor(TokenFgMuted)),
	),

	RecipeVariant(KeyVariant, string(CalloutSubtle),
		RootStyle(BgColor(TokenPaletteSubtle)),
		PartStyle(calloutTitle, TextColor(TokenPaletteFg)),
	),
	RecipeVariant(KeyVariant, string(CalloutOutline),
		RootStyle(Border(), BorderColor(TokenPaletteBorder)),
	),
	RecipeVariant(KeyVariant, string(CalloutSolid),
		RootStyle(BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast)),
		PartStyle(calloutIcon, TextColor(TokenPaletteContrast)),
		PartStyle(calloutBody, TextColor(TokenPaletteContrast)),
	),

	RecipeVariant(KeySize, string(CalloutSizeSm),
		RootStyle(Px(3), Py(2), TextSm()),
		PartStyle(calloutIcon, W(4), H(4)),
	),
	RecipeVariant(KeySize, string(CalloutSizeMd),
		RootStyle(Px(4), Py(3), TextBase()),
		PartStyle(calloutIcon, W(5), H(5)),
	),
	RecipeVariant(KeySize, string(CalloutSizeLg),
		RootStyle(Px(5), Py(4), TextLg()),
		PartStyle(calloutIcon, W(6), H(6)),
	),

	RecipeDefault(KeyVariant, string(CalloutSubtle)),
	RecipeDefault(KeySize, string(CalloutSizeMd)),
)
