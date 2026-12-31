package tour

// recipe is the tour's default look. Apps can extend it.
//
// The spotlight is a transparent box over the target with a vast, half
// transparent black outline, so everything but the target is dimmed, in
// either colour scheme, while the page stays usable.
var recipe = NewRecipe("tour",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partSpotlight,
			Fixed(), M(0), CssP(0), Border(Number(0)), BgTransparent(), RoundedMd(), OverflowVisible(),
			Outline(Rem(400)), OutlineSolid(), OutlineBlackAlpha(600),
			PointerEventsNone(),
			Transition(Literal("top, left, width, height")), Duration(250), Ease(Literal("ease-out")),
			MotionReduce(TransitionNone()),
		),
		PartStyle(partContent,
			Flex(), FlexCol(), Gap(2), MaxWBy(Calc(Subtract(Percent(100), Rem(2)))), CssP(4),
			RoundedLg(), Border(), BorderColor(TokenEdge), BgColor(TokenSurfaceCard), TextColor(TokenInk), ShadowLg(),
			Not(SelectorParam(":popover-open"), Hidden()),
			FocusVisible(OutlineColor(TokenPaletteHalo)),
		),
		PartStyle(partCloseTrigger,
			Absolute(), CssTop(2), End(2), InlineFlex(), ItemsCenter(), JustifyCenter(), W(7), H(7), RoundedMd(),
			Border(Number(0)), BgTransparent(), TextColor(TokenInkSoft), CursorPointer(),
			Hover(BgColor(TokenSurfaceTint), TextColor(TokenInk)),
			FocusVisible(OutlineColor(TokenPaletteHalo)),
		),
		PartStyle(partTitle, M(0), Pe(8), FontSemibold(), TextBase()),
		PartStyle(partDescription, TextSm(), TextColor(TokenInkSoft)),
		PartStyle(partControl, Flex(), ItemsCenter(), JustifyBetween(), Gap(3), Mt(2)),
		PartStyle(partProgressText, TextXs(), TextColor(TokenInkSoft)),
		PartStyle(partActions, Flex(), Gap(2)),
		PartStyle(partActionTrigger,
			buttonStyle(
				CssData(append([]ApplyProp{SelectorParam("importance=primary")}, primaryStyle...)...),
				CssData(SelectorParam("importance=secondary"), BgTransparent(), BorderColor(TokenEdge), Hover(BgColor(TokenSurfaceTint))),
			)...,
		),
		PartStyle(partTrigger, buttonStyle(primaryStyle...)...),
	),

	RecipeVariant(KeySize, string(SizeSm), PartStyle(partContent, W(64))),
	RecipeVariant(KeySize, string(SizeMd), PartStyle(partContent, W(80))),
	RecipeVariant(KeySize, string(SizeLg), PartStyle(partContent, W(96))),

	RecipeDefault(KeySize, string(SizeMd)),
)

// primaryStyle fills a button with the palette's colour.
var primaryStyle = []ApplyProp{
	BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill), BorderTransparent(),
	Hover(BgColor(TokenPaletteFillHover)),
}

// buttonStyle is the shape of the tour's buttons, with extra props.
func buttonStyle(extra ...ApplyProp) []ApplyProp {
	return append([]ApplyProp{
		InlineFlex(), ItemsCenter(), JustifyCenter(), Gap(2), H(8), Px(3), RoundedMd(),
		TextSm(), FontMedium(), TextColor(TokenInk), Border(), CursorPointer(),
		TransitionColors(), Duration(150),
		FocusVisible(OutlineColor(TokenPaletteHalo)),
	}, extra...)
}
