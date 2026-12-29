package alert

// recipe is the alert's default look. Apps can extend it.
var recipe = NewRecipe("alert",
	RecipeBase(
		RootStyle(
			Flex(), ItemsStart(), RoundedLg(), TextColor(TokenPaletteFg),
			Border(), BorderSolid(), BorderTransparent(),
			// The close button hides the alert with the hidden attribute.
			Is(SelectorParam("[hidden]"), Hidden()),
		),
		PartStyle(partIndicator, InlineFlex(), FlexNone(), ItemsCenter(), JustifyCenter(), DirectChildren(WFull(), HFull())),
		PartStyle(partContent, Flex(), FlexCol(), Gap(1), FlexBy(Number(1)), MinW(0)),
		PartStyle(partTitle, FontSemibold()),
		PartStyle(partCloseArea, FlexNone(), NegMy(1), NegMe(1)),
	),

	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(BgColor(TokenPaletteSubtle)),
	),
	RecipeVariant(KeyVariant, string(Surface),
		RootStyle(BgColor(TokenPaletteSubtle), BorderColor(TokenPaletteMuted)),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(BorderColor(TokenPaletteBorder)),
	),
	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast)),
	),

	RecipeVariant(KeySize, string(SizeSm),
		RootStyle(Gap(2), Px(3), Py(2), TextXs()),
		PartStyle(partIndicator, W(4), H(4)),
	),
	RecipeVariant(KeySize, string(SizeMd),
		RootStyle(Gap(3), Px(4), Py(3), TextSm()),
		PartStyle(partIndicator, W(5), H(5)),
	),
	RecipeVariant(KeySize, string(SizeLg),
		RootStyle(Gap(3), Px(4), Py(4), TextBase()),
		PartStyle(partIndicator, W(5), H(5)),
	),

	RecipeDefault(KeyVariant, string(Subtle)),
	RecipeDefault(KeySize, string(SizeMd)),
)
