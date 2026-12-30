package tooltip

// recipe is the tooltip's default look. Apps can extend it.
var recipe = NewRecipe("tooltip",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), Gap(2), H(10), Px(4),
			Border(), BorderColor(TokenEdge), RoundedMd(), BgColor(TokenSurface), TextColor(TokenInk),
			TextSm(), FontMedium(), CursorPointer(), SelectNone(), WhitespaceNowrap(),
			Hover(BgColor(TokenSurfaceSoft)),
			FocusVisible(OutlineColor(TokenHalo)),
		),
		PartStyle(partPositioner,
			Border(Number(0)), CssP(2), BgTransparent(), OverflowVisible(), InsetAuto(),
			TransitionOpacity(), Duration(100),
			Starting(Open(Opacity(Number(0)))),
		),
		PartStyle(partContent,
			Relative(), MaxWXs(), Px(2), Py(1), RoundedMd(), ShadowMd(),
			BgColor(TokenSurfaceInverse), BorderColor(TokenSurfaceInverse), TextColor(TokenInkInverse),
			TextXs(), FontMedium(),
		),
	),
)
