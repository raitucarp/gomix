package splitter

// recipe is the splitter's default look. Apps can extend it.
var recipe = NewRecipe("splitter",
	RecipeBase(
		RootStyle(Flex(), WFull(), HFull(), MinH(0), CssData(SelectorParam("dragging"), SelectNone())),
		PartStyle(partPanel, Basis(Number(0)), Shrink(), MinW(0), MinH(0), OverflowAuto()),
		PartStyle(partResizeTrigger,
			Relative(), FlexNone(), Flex(), ItemsCenter(), JustifyCenter(), TouchNone(),
			BgColor(TokenEdge), OutlineNone(),
			Hover(BgColor(TokenEdgeStrong)),
			FocusVisible(BgColor(TokenPaletteFill)),
			CssData(SelectorParam("disabled"), CursorDefault(), BgColor(TokenEdgeSoft)),
		),
		PartStyle(partIndicator, FlexNone(), RoundedFull(), BgColor(TokenEdgeStrong), Border(), BorderColor(TokenSurface)),
	),

	RecipeVariant(KeyOrientation, string(OrientationHorizontal),
		RootStyle(FlexRow()),
		PartStyle(partResizeTrigger, WPx(), MxBy(ValuePx(-1)), Z(1), CursorColResize()),
		PartStyle(partIndicator, W(1), H(6)),
	),
	RecipeVariant(KeyOrientation, string(OrientationVertical),
		RootStyle(FlexCol()),
		PartStyle(partResizeTrigger, HPx(), MyBy(ValuePx(-1)), Z(1), CursorRowResize()),
		PartStyle(partIndicator, W(6), H(1)),
	),

	RecipeDefault(KeyOrientation, string(OrientationHorizontal)),
)
