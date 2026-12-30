package dateinput

// fieldStyle is the look shared by the native input and the segments'
// group, so both modes look alike.
var fieldStyle = []ApplyProp{
	InlineFlex(), ItemsCenter(), Px(3), RoundedMd(), TextColor(TokenFg), BgColor(TokenBg),
	OutlineNone(), Transition(), TabularNums(),
	StateInvalid(BorderColor(TokenBorderError)),
	In(SelectorParam("[data-invalid]"), BorderColor(TokenBorderError)),
	In(SelectorParam("[data-disabled]"), Opacity(Number(0.5)), CursorNotAllowed()),
}

// recipe is the date input's default look. Apps can extend it.
var recipe = NewRecipe("date-input",
	RecipeBase(
		RootStyle(InlineFlex(), FlexCol(), Gap(2)),
		PartStyle(partLabel, TextSm(), FontMedium(), TextColor(TokenFg)),
		PartStyle(partInput, append(fieldStyle,
			FocusVisible(OutlineSolid(), OutlineOffset(ValuePx(-1)), OutlineColor(TokenPaletteFocusRing)),
		)...),
		PartStyle(partControl, append(fieldStyle, Gap(1),
			FocusWithin(OutlineSolid(), OutlineOffset(ValuePx(-1)), OutlineColor(TokenPaletteFocusRing)),
		)...),
		PartStyle(partSegment,
			Px(1), RoundedSm(), TextCenter(), CaretTransparent(), OutlineNone(),
			Focus(BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast)),
			CssData(SelectorParam("placeholder-shown"), TextColor(TokenFgSubtle)),
		),
		PartStyle(partSeparator, TextColor(TokenFgMuted)),
	),

	RecipeVariant(KeyVariant, string(Outline),
		PartStyle(partInput, Border(), BorderColor(TokenBorder)),
		PartStyle(partControl, Border(), BorderColor(TokenBorder)),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partInput, Border(), BorderColor(TokenBgMuted), BgColor(TokenBgMuted)),
		PartStyle(partControl, Border(), BorderColor(TokenBgMuted), BgColor(TokenBgMuted)),
	),
	RecipeVariant(KeyVariant, string(Flushed),
		PartStyle(partInput, BorderB(), BorderColor(TokenBorder), RoundedNone(), Px(0)),
		PartStyle(partControl, BorderB(), BorderColor(TokenBorder), RoundedNone(), Px(0)),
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
