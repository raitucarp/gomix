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
		PartStyle(partSeparator, TextColor(TokenFgMuted)),
	),

	RecipeVariant(KeySize, string(SizeSm), RootStyle(TextXs(), MinW(4), H(4), Px(1))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(TextSm(), MinW(5), H(5), Px(1))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(TextBase(), MinW(6), H(6), Px(2))),

	RecipeVariant(KeyVariant, string(Raised),
		RootStyle(
			BgColor(TokenPaletteSubtle), TextColor(TokenPaletteFg),
			// Sides set one by one: the declarations are sorted by name, so a
			// border-width shorthand would undo the thicker bottom edge.
			BorderX(), BorderT(), BorderB(Literal("2px")), BorderColor(TokenPaletteEmphasized),
		),
	),
	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast)),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(BgColor(TokenPaletteMuted), TextColor(TokenPaletteFg)),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(Border(), BorderColor(TokenPaletteBorder), TextColor(TokenPaletteFg)),
	),
	RecipeVariant(KeyVariant, string(Surface),
		RootStyle(BgColor(TokenPaletteSubtle), Border(), BorderColor(TokenPaletteMuted), TextColor(TokenPaletteFg)),
	),
	RecipeVariant(KeyVariant, string(Plain),
		RootStyle(TextColor(TokenPaletteFg)),
	),

	RecipeDefault(KeyVariant, string(Raised)),
	RecipeDefault(KeySize, string(SizeMd)),
)
