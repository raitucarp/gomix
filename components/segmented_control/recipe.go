package segmented_control

// chosenWithoutHighlight selects the chosen item while the sliding
// highlight is not in charge, so it is shaded by CSS alone.
var chosenWithoutHighlight = SelectorParam(".gomix-segmented-control:not([data-animated]) > :has(:checked)")

// recipe is the segmented control's default look.
var recipe = NewRecipe("segmented-control",
	RecipeBase(
		RootStyle(
			Relative(), InlineFlex(), CssP(1), Gap(1),
			BgColor(TokenSurfaceTint), RoundedMd(), Shadow(insetHairline),
			CssData(SelectorParam("disabled"), Opacity(Number(0.6))),
		),
		PartStyle(partIndicator,
			Absolute(), CssTop(0), CssLeft(0), Z(0), RoundedSm(),
			BgColor(TokenSurface), Shadow(raised),
			TransitionTransform(), Duration(200),
			Is(SelectorParam("[hidden]"), Hidden()),
		),
		PartStyle(partItem,
			Relative(), Z(1), Flex(), ItemsCenter(), JustifyCenter(), Gap(2),
			RoundedSm(), FontMedium(), WhitespaceNowrap(), SelectNone(), CursorPointer(),
			TextColor(TokenInkSoft), TransitionColors(),
			Hover(TextColor(TokenInk)),
			Has(SelectorParam(":checked"), TextColor(TokenInk)),
			Is(chosenWithoutHighlight, BgColor(TokenSurface), Shadow(raised)),
			Has(SelectorParam(":focus-visible"), Shadow(focusRing)),
			CssData(SelectorParam("disabled"), Opacity(Number(0.5)), CursorNotAllowed(), Hover(TextColor(TokenInkSoft))),
		),
		PartStyle(partInput, SrOnly(), OverflowHidden()), // SrOnly alone emits overflow:overflow
		PartStyle(partItemText, InlineFlex(), ItemsCenter(), Gap(2)),
	),

	RecipeVariant(KeyOrientation, string(OrientationHorizontal), RootStyle(FlexRow())),
	RecipeVariant(KeyOrientation, string(OrientationVertical), RootStyle(FlexCol(), ItemsStretch())),

	RecipeVariant(KeySize, string(SizeXs), PartStyle(partItem, H(6), Px(2), TextXs())),
	RecipeVariant(KeySize, string(SizeSm), PartStyle(partItem, H(8), Px(3), TextSm())),
	RecipeVariant(KeySize, string(SizeMd), PartStyle(partItem, H(9), Px(4), TextSm())),
	RecipeVariant(KeySize, string(SizeLg), PartStyle(partItem, H(10), Px(5), TextBase())),

	RecipeDefault(KeySize, string(SizeMd)),
)
