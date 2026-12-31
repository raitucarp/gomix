package field

// recipe is the field's default look. Apps can extend it.
var recipe = NewRecipe("field",
	RecipeBase(
		RootStyle(Flex(), FlexCol(), Gap(2), WFull(), Relative()),
		PartStyle(partLabel,
			InlineFlex(), ItemsCenter(), Gap(1), SelectNone(),
			TextSm(), FontMedium(), TextColor(TokenInk),
			StateDisabled(Opacity(Number(0.5))),
		),
		PartStyle(partRequiredIndicator,
			TextColor(TokenInkError),
			Is(SelectorParam("[hidden]"), Hidden()),
		),
		PartStyle(partHelperText, TextXs(), TextColor(TokenInkSoft)),
		PartStyle(partErrorText,
			InlineFlex(), ItemsCenter(), Gap(1),
			TextXs(), FontMedium(), TextColor(TokenInkError),
			Is(SelectorParam("[hidden]"), Hidden()),
		),
		PartStyle(partErrorIcon, FlexNone()),
	),

	RecipeVariant(KeyOrientation, string(OrientationVertical)),
	RecipeVariant(KeyOrientation, string(OrientationHorizontal),
		RootStyle(FlexRow(), FlexWrap(), ItemsCenter(), GapX(4), GapY(2),
			DirectChildren(Grow(), Basis(Number(0)), MinW(0)),
		),
		PartStyle(partLabel, FlexNone(), W(32)),
		PartStyle(partHelperText, BasisFull(), Ps(36)),
		PartStyle(partErrorText, BasisFull(), Ps(36)),
	),

	RecipeDefault(KeyOrientation, string(OrientationVertical)),
)
