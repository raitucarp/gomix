package radio_indicator

// recipe is the radio indicator's default look. Apps can extend it. Circles
// use a 50% radius: RoundedFull writes calc(infinity+1px), which is not
// valid CSS.
var recipe = NewRecipe("radio-indicator",
	RecipeBase(
		RootStyle(
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(),
			Border(), BorderColor(TokenEdge), Rounded(Percent(50)),
			TextColor(TokenPaletteOnFill), TransitionColors(),
			whenIn(disabledSelectors, Opacity(Number(0.5)), CursorNotAllowed()),
			whenIn(focusSelectors, OutlineSolid(), OutlineColor(TokenPaletteHalo)),
		),
		PartStyle(partDot,
			Hidden(), WFraction(0.4), HFraction(0.4), Rounded(Percent(50)), BgCurrent(),
			whenParentChecked(Block()),
		),
	),

	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(
			BorderColor(TokenEdgeStrong),
			whenChecked(BgColor(TokenPaletteFill), BorderColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
		),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(
			BgColor(TokenPaletteSurfaceTint), BorderColor(TokenPaletteSurfaceTint),
			whenChecked(TextColor(TokenPaletteInk)),
		),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(whenChecked(BorderColor(TokenPaletteFill), TextColor(TokenPaletteInk))),
		PartStyle(partDot, WFraction(0.6), HFraction(0.6)),
	),
	RecipeVariant(KeyVariant, string(Inverted),
		RootStyle(BgColor(TokenSurface), whenChecked(BorderColor(TokenPaletteFill), TextColor(TokenPaletteFill))),
	),
	RecipeVariant(keyFilled, "true", RootStyle(BgColor(TokenSurface))),

	RecipeVariant(KeySize, string(SizeXs), RootStyle(W(3), H(3))),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(SizeFraction(3.5))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(W(4), H(4))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(W(5), H(5))),

	RecipeDefault(KeyVariant, string(Solid)),
	RecipeDefault(KeySize, string(SizeMd)),
)

// keyFilled is the variant key Filled sets.
const keyFilled VariantKey = "filled"
