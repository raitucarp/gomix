package toggle

// recipe is the toggle's default look. Apps can extend it.
var recipe = NewRecipe("toggle",
	RecipeBase(
		RootStyle(
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(),
			FontFamilyBy(Literal("inherit")), FontMedium(), WhitespaceNowrap(), SelectNone(), CursorPointer(),
			Border(), BorderSolid(), BorderTransparent(), RoundedMd(),
			BgTransparent(), TextColor(TokenInk), TransitionColors(), Duration(150),
			Hover(BgColor(TokenSurfaceTint)),
			FocusVisible(OutlineSolid(), OutlineColor(TokenPaletteHalo), OutlineOffset(Literal("2px"))),
			StateDisabled(Opacity(Number(0.5)), CursorNotAllowed()),
		),
		PartStyle(partIcon, FlexNone(), WBy(ValueEm(1.25)), HValueBy(ValueEm(1.25))),
	),

	RecipeVariant(KeyVariant, string(Ghost),
		RootStyle(StatePressed(BgColor(TokenPaletteSurfaceTint), TextColor(TokenPaletteInk))),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(
			BorderColor(TokenEdge),
			StatePressed(BgColor(TokenPaletteSurfaceSoft), BorderColor(TokenPaletteEdge), TextColor(TokenPaletteInk)),
		),
	),
	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(
			BgColor(TokenSurfaceTint), Hover(BgColor(TokenSurfaceStrong)),
			StatePressed(BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
		),
	),

	RecipeVariant(KeySize, string(SizeXs), RootStyle(H(8), MinW(8), Px(2), Gap(1), TextXs())),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(H(9), MinW(9), Px(2), Gap(2), TextSm())),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(H(10), MinW(10), Px(3), Gap(2), TextSm())),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(H(11), MinW(11), Px(4), Gap(2), TextBase())),

	RecipeDefault(KeyVariant, string(Ghost)),
	RecipeDefault(KeySize, string(SizeMd)),
)
