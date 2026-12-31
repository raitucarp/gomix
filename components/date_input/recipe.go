package dateinput

// fieldStyle is the look shared by the native input and the segments'
// group, so both modes look alike.
var fieldStyle = []ApplyProp{
	InlineFlex(), ItemsCenter(), Px(3), RoundedMd(), TextColor(TokenInk), BgColor(TokenSurface),
	OutlineNone(), Transition(), TabularNums(),
	StateInvalid(BorderColor(TokenEdgeError)),
	In(SelectorParam("[data-invalid]"), BorderColor(TokenEdgeError)),
	In(SelectorParam("[data-disabled]"), Opacity(Number(0.5)), CursorNotAllowed()),
}

// recipe is the date input's default look. Apps can extend it.
var recipe = NewRecipe("date-input",
	RecipeBase(
		RootStyle(InlineFlex(), FlexCol(), Gap(2)),
		PartStyle(partLabel, TextSm(), FontMedium(), TextColor(TokenInk)),
		PartStyle(partInput, append(fieldStyle,
			FocusVisible(OutlineSolid(), OutlineOffset(ValuePx(-1)), OutlineColor(TokenPaletteHalo)),
		)...),
		PartStyle(partControl, append(fieldStyle, Gap(1),
			FocusWithin(OutlineSolid(), OutlineOffset(ValuePx(-1)), OutlineColor(TokenPaletteHalo)),
		)...),
		PartStyle(partSegment,
			Px(1), RoundedSm(), TextCenter(), CaretTransparent(), OutlineNone(),
			Focus(BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
			CssData(SelectorParam("placeholder-shown"), TextColor(TokenInkFaint)),
		),
		PartStyle(partSeparator, TextColor(TokenInkSoft)),
	),

	RecipeVariant(KeyVariant, string(Outline),
		PartStyle(partInput, Border(), BorderColor(TokenEdge)),
		PartStyle(partControl, Border(), BorderColor(TokenEdge)),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partInput, Border(), BorderColor(TokenSurfaceTint), BgColor(TokenSurfaceTint)),
		PartStyle(partControl, Border(), BorderColor(TokenSurfaceTint), BgColor(TokenSurfaceTint)),
	),
	RecipeVariant(KeyVariant, string(Flushed),
		PartStyle(partInput, BorderB(), BorderColor(TokenEdge), RoundedNone(), Px(0)),
		PartStyle(partControl, BorderB(), BorderColor(TokenEdge), RoundedNone(), Px(0)),
	),

	RecipeVariant(KeySize, string(SizeXs),
		PartStyle(partInput, H(8), TextXs()),
		PartStyle(partControl, H(8), TextXs()),
	),
	RecipeVariant(KeySize, string(SizeSm),
		PartStyle(partInput, H(9), TextSm()),
		PartStyle(partControl, H(9), TextSm()),
	),
	RecipeVariant(KeySize, string(SizeMd),
		PartStyle(partInput, H(10), TextSm()),
		PartStyle(partControl, H(10), TextSm()),
	),
	RecipeVariant(KeySize, string(SizeLg),
		PartStyle(partInput, H(11), TextBase()),
		PartStyle(partControl, H(11), TextBase()),
	),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
)
