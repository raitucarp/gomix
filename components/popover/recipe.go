package popover

// recipe is the popover's default look. Apps can extend it.
//
// The positioner is the popover element: transparent, with padding that
// keeps the panel clear of the trigger. The content part inside it is the
// panel.
var recipe = NewRecipe("popover",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), Gap(2), H(10), Px(4),
			Border(), BorderColor(TokenEdge), RoundedMd(), BgColor(TokenSurface), TextColor(TokenInk),
			TextSm(), FontMedium(), CursorPointer(), SelectNone(), WhitespaceNowrap(),
			Hover(BgColor(TokenSurfaceSoft)),
			FocusVisible(OutlineColor(TokenPaletteHalo)),
		),
		PartStyle(partPositioner,
			Border(Number(0)), CssP(2), BgTransparent(), TextColor(TokenInk), OverflowVisible(), InsetAuto(),
			TransitionOpacity(), Duration(150),
			Starting(Open(Opacity(Number(0)))),
		),
		PartStyle(partContent,
			Relative(), Flex(), FlexCol(),
			BgColor(TokenSurfaceCard), Border(), BorderColor(TokenEdge), RoundedLg(), ShadowLg(),
			TextSm(), TextColor(TokenInk),
		),
		PartStyle(partArrow, arrowStyle()...),
		PartStyle(partHeader, Flex(), FlexCol(), Gap(1), Px(4), Pt(4), Pe(10)),
		PartStyle(partTitle, M(0), TextBase(), FontSemibold(), TextColor(TokenInk)),
		PartStyle(partDescription, M(0), TextSm(), TextColor(TokenInkSoft)),
		PartStyle(partBody, Flex(), FlexCol(), Gap(3), CssP(4)),
		PartStyle(partFooter, Flex(), ItemsCenter(), JustifyEnd(), Gap(2), Px(4), Pb(4)),
		PartStyle(partCloseTrigger,
			Absolute(), CssTop(2), End(2), InlineFlex(), ItemsCenter(), JustifyCenter(), W(7), H(7),
			Border(Number(0)), RoundedMd(), BgTransparent(), TextColor(TokenInkSoft), CursorPointer(),
			Hover(BgColor(TokenSurfaceSoft), TextColor(TokenInk)),
			FocusVisible(OutlineColor(TokenPaletteHalo)),
		),
	),

	RecipeVariant(KeySize, string(SizeXs), PartStyle(partContent, W(48))),
	RecipeVariant(KeySize, string(SizeSm), PartStyle(partContent, W(64))),
	RecipeVariant(KeySize, string(SizeMd), PartStyle(partContent, W(80))),
	RecipeVariant(KeySize, string(SizeLg), PartStyle(partContent, W(96))),

	RecipeDefault(KeySize, string(SizeMd)),
)
