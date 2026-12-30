package checkbox_indicator

// recipe is the checkbox indicator's default look. Apps can extend it.
var recipe = NewRecipe("checkbox-indicator",
	RecipeBase(
		RootStyle(
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(),
			Border(), BorderColor(TokenEdge), RoundedSm(),
			TextColor(TokenPaletteOnFill), TransitionColors(),
			whenIn(disabledSelectors, Opacity(Number(0.5)), CursorNotAllowed()),
			whenIn(focusSelectors, OutlineSolid(), OutlineColor(TokenPaletteHalo)),
		),
		PartStyle(partCheck, Hidden(), whenParentIn(checkedSelectors, Block())),
		PartStyle(partIndeterminate, Hidden(), whenParentIn(indeterminateSelectors, Block())),
	),

	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(
			BorderColor(TokenEdgeStrong),
			whenMarked(BgColor(TokenPaletteFill), BorderColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
		),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(whenMarked(BorderColor(TokenPaletteFill), TextColor(TokenPaletteInk))),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(
			BgColor(TokenPaletteSurfaceTint), BorderColor(TokenPaletteSurfaceTint),
			whenMarked(TextColor(TokenPaletteInk)),
		),
	),
	RecipeVariant(KeyVariant, string(Plain),
		RootStyle(BorderTransparent(), whenMarked(TextColor(TokenPaletteInk))),
	),
	RecipeVariant(KeyVariant, string(Inverted),
		RootStyle(TextColor(TokenPaletteInk), whenMarked(BorderColor(TokenPaletteFill))),
	),
	RecipeVariant(keyFilled, "true", RootStyle(BgColor(TokenSurface))),

	RecipeVariant(KeySize, string(SizeXs), RootStyle(W(3), H(3), TextSizeBy(Rem(0.625)))),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(SizeFraction(3.5), TextXs())),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(W(4), H(4), TextSizeBy(Rem(0.875)))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(W(5), H(5), TextBase())),

	RecipeDefault(KeyVariant, string(Solid)),
	RecipeDefault(KeySize, string(SizeMd)),
)

// keyFilled is the variant key Filled sets.
const keyFilled VariantKey = "filled"
