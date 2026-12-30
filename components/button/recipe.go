package button

// recipe is the button's default look. Apps can extend it.
var recipe = NewRecipe("button",
	RecipeBase(
		RootStyle(
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(), Relative(),
			FontFamilyBy(Literal("inherit")), FontMedium(), WhitespaceNowrap(),
			SelectNone(), CursorPointer(), NoUnderline(),
			Border(), BorderSolid(), BorderTransparent(), BgTransparent(), RoundedMd(),
			TransitionColors(), Duration(150),
			FocusVisible(OutlineSolid(), OutlineColor(TokenPaletteHalo), OutlineOffset(Literal("2px"))),
			StateDisabled(Opacity(Number(0.5)), CursorNotAllowed()),
			StateLoading(CursorProgress()),
			// An icon-only button (IconButton, CloseButton) is square,
			// whatever its size's padding.
			Is(SelectorParam("[data-icon-only][data-size]"), Px(0), AspectSquare()),
		),
		PartStyle(partIcon, FlexNone(), WBy(ValueEm(1.25)), HValueBy(ValueEm(1.25))),
		PartStyle(partContent, InlineFlex(), ItemsCenter(), GapBy(ValueEm(0.5)), Opacity(Number(0))),
		PartStyle(partOverlay, Absolute(), Inset(0), Flex(), ItemsCenter(), JustifyCenter()),
	),

	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(
			BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill),
			Hover(BgColor(TokenPaletteFillHover)), StateExpanded(BgColor(TokenPaletteFillHover)),
		),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(
			BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk),
			Hover(BgColor(TokenPaletteSurfaceTint)), StateExpanded(BgColor(TokenPaletteSurfaceTint)),
		),
	),
	RecipeVariant(KeyVariant, string(Surface),
		RootStyle(
			BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk), BorderColor(TokenPaletteSurfaceTint),
			Hover(BgColor(TokenPaletteSurfaceTint)), StateExpanded(BgColor(TokenPaletteSurfaceTint)),
		),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(
			BorderColor(TokenPaletteEdge), TextColor(TokenPaletteInk),
			Hover(BgColor(TokenPaletteSurfaceSoft)), StateExpanded(BgColor(TokenPaletteSurfaceSoft)),
		),
	),
	RecipeVariant(KeyVariant, string(Ghost),
		RootStyle(
			BgTransparent(), TextColor(TokenPaletteInk),
			Hover(BgColor(TokenPaletteSurfaceSoft)), StateExpanded(BgColor(TokenPaletteSurfaceSoft)),
		),
	),
	RecipeVariant(KeyVariant, string(Plain),
		RootStyle(TextColor(TokenPaletteInk), Hover(Underline())),
	),

	RecipeVariant(KeySize, string(Size2xs), RootStyle(H(6), MinW(6), Px(2), Gap(1), TextXs(), RoundedSm())),
	RecipeVariant(KeySize, string(SizeXs), RootStyle(H(8), MinW(8), Px(3), Gap(1), TextXs(), RoundedSm())),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(H(9), MinW(9), Px(3), Gap(2), TextSm())),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(H(10), MinW(10), Px(4), Gap(2), TextSm())),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(H(11), MinW(11), Px(5), Gap(3), TextBase())),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(H(12), MinW(12), Px(5), Gap(3), TextBase(), RoundedLg())),
	RecipeVariant(KeySize, string(Size2xl), RootStyle(H(16), MinW(16), Px(7), Gap(3), TextLg(), RoundedLg())),

	RecipeDefault(KeyVariant, string(Solid)),
	RecipeDefault(KeySize, string(SizeMd)),
)
