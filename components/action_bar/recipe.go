package action_bar

// recipe is the action bar's default look. Apps can extend it.
//
// The positioner is the popover element, fixed to the bottom of the
// page; the content part inside it is the bar.
var recipe = NewRecipe("action-bar",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partPositioner,
			Border(Number(0)), CssP(0), BgTransparent(), TextColor(TokenFg), OverflowVisible(),
			TopAuto(), CssBottom(4), MaxWNone(),
			TransitionOpacity(), Duration(200),
			Open(Opacity(Number(1))),
			Starting(Open(Opacity(Number(0)))),
		),
		PartStyle(partContent,
			Flex(), ItemsCenter(), Gap(3), Px(3), Py(2),
			BgColor(TokenBgPanel), Border(), BorderColor(TokenBorder), RoundedLg(), ShadowLg(),
			TextSm(),
		),
		PartStyle(partSelection,
			InlineFlex(), ItemsCenter(), H(8), Px(3), Gap(1),
			Border(), BorderColor(TokenBorder), BorderDashed(), RoundedMd(), FontMedium(), WhitespaceNowrap(),
		),
		PartStyle(partSelectionCount, TabularNums()),
		PartStyle(partSeparator, Block(), W(0), H(5), Border(Number(0)), BorderS(), BorderColor(TokenBorder)),
		PartStyle(partCloseTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), W(8), H(8), RoundedMd(),
			Border(Number(0)), BgTransparent(), TextColor(TokenFgMuted), CursorPointer(),
			Hover(BgColor(TokenBgMuted), TextColor(TokenFg)),
			FocusVisible(OutlineColor(TokenPaletteFocusRing)),
		),
	),

	RecipeVariant(keyPlacement, string(PlacementBottomStart),
		PartStyle(partPositioner, EndAuto(), Start(4)),
	),
	RecipeVariant(keyPlacement, string(PlacementBottomEnd),
		PartStyle(partPositioner, StartAuto(), End(4)),
	),

	RecipeDefault(keyPlacement, string(PlacementBottom)),
)
