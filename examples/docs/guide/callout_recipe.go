package guide

// calloutRecipe is the callout's default look. Its colours are palette
// tokens, so one recipe serves every palette in light and dark mode.
var calloutRecipe = NewRecipe("guide-callout",
	RecipeBase(
		RootStyle(CssFlex(), ItemsStart(), Gap(3), RoundedLg(), TextColor(TokenInk)),
		PartStyle(calloutIcon, FlexNone(), TextColor(TokenPaletteInk)),
		PartStyle(calloutTitle, FontSemibold()),
		PartStyle(calloutBody, TextColor(TokenInkSoft)),
	),

	RecipeVariant(KeyVariant, string(CalloutSubtle),
		RootStyle(BgColor(TokenPaletteSurfaceSoft)),
		PartStyle(calloutTitle, TextColor(TokenPaletteInk)),
	),
	RecipeVariant(KeyVariant, string(CalloutOutline),
		RootStyle(Border(), BorderColor(TokenPaletteEdge)),
	),
	RecipeVariant(KeyVariant, string(CalloutSolid),
		RootStyle(BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
		PartStyle(calloutIcon, TextColor(TokenPaletteOnFill)),
		PartStyle(calloutBody, TextColor(TokenPaletteOnFill)),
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
