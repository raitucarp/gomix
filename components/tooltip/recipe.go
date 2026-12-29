package tooltip

// recipe is the tooltip's default look. Apps can extend it.
var recipe = NewRecipe("tooltip",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), Gap(2), H(10), Px(4),
			Border(), BorderColor(TokenBorder), RoundedMd(), BgColor(TokenBg), TextColor(TokenFg),
			TextSm(), FontMedium(), CursorPointer(), SelectNone(), WhitespaceNowrap(),
			Hover(BgColor(TokenBgSubtle)),
			FocusVisible(OutlineColor(TokenFocusRing)),
		),
		PartStyle(partPositioner,
			Border(Number(0)), CssP(2), BgTransparent(), OverflowVisible(), InsetAuto(),
			TransitionOpacity(), Duration(100),
			Starting(Open(Opacity(Number(0)))),
		),
		PartStyle(partContent,
			Relative(), MaxWXs(), Px(2), Py(1), RoundedMd(), ShadowMd(),
			BgColor(TokenBgInverted), BorderColor(TokenBgInverted), TextColor(TokenFgInverted),
			TextXs(), FontMedium(),
		),
	),
)
