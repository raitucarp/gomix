package kbd

// recipe is the key's default look: a small monospaced cap in the
// palette's colours.
var recipe = NewRecipe("kbd",
	RecipeBase(
		RootStyle(
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(),
			FontMono(), FontMedium(), WhitespacePre(), RoundedSm(),
		),
		PartStyle(partGroup, InlineFlex(), ItemsCenter(), Gap(1), FontSans()),
		PartStyle(partSeparator, TextColor(TokenInkSoft)),
	),

	RecipeVariant(KeySize, string(SizeSm), RootStyle(TextXs(), MinW(4), H(4), Px(1))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(TextSm(), MinW(5), H(5), Px(1))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(TextBase(), MinW(6), H(6), Px(2))),

	RecipeVariant(KeyVariant, string(Raised),
		RootStyle(
			BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk),
			// Sides set one by one: the declarations are sorted by name, so a
			// border-width shorthand would undo the thicker bottom edge.
			BorderX(), BorderT(), BorderB(Literal("2px")), BorderColor(TokenPaletteSurfaceStrong),
		),
	),
	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(BgColor(TokenPaletteSurfaceTint), TextColor(TokenPaletteInk)),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(Border(), BorderColor(TokenPaletteEdge), TextColor(TokenPaletteInk)),
	),
	RecipeVariant(KeyVariant, string(Surface),
		RootStyle(BgColor(TokenPaletteSurfaceSoft), Border(), BorderColor(TokenPaletteSurfaceTint), TextColor(TokenPaletteInk)),
	),
	RecipeVariant(KeyVariant, string(Plain),
		RootStyle(TextColor(TokenPaletteInk)),
	),

	RecipeDefault(KeyVariant, string(Raised)),
	RecipeDefault(KeySize, string(SizeMd)),
)
