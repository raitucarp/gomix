package color_picker

// hiddenWhileHidden keeps a part with the hidden attribute out of view,
// though the recipe gives it a display.
var hiddenWhileHidden = Is(SelectorParam("[hidden]"), Hidden())

// closedPopover keeps the popover content out of view while closed, though
// the recipe gives it a display.
var closedPopover = Is(SelectorParam("[popover]:not(:popover-open)"), Hidden())

// thumbLook is the look the area thumb and the slider thumbs share: a
// circle of the colour with a light edge.
var thumbLook = []ApplyProp{
	Absolute(), W(4), H(4), MtBy(ValuePx(-8.0)), MsBy(ValuePx(-8.0)), circle,
	BgCurrent(), Shadow(thumbEdge), OutlineNone(), CursorPointer(),
	FocusVisible(Shadow(focusRing)),
}

// swatchLook is a colour chip: the element's text colour, painted by a
// pseudo-element over a checkerboard, as on a colour swatch.
var swatchLook = []ApplyProp{
	Relative(), InlineBlock(), FlexNone(), OverflowHidden(), RoundedSm(), W(5), H(5),
	Bg(checkerboard), BgSize(checkerboardTile),
	After(Content(Literal(`""`)), Absolute(), Inset(0), BgCurrent(), Shadow(hairline), RoundedSm()),
}

// buttonLook is the look of the small square buttons.
var buttonLook = []ApplyProp{
	InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(),
	Border(), BorderColor(TokenEdge), RoundedMd(), BgColor(TokenSurface), TextColor(TokenInk),
	CursorPointer(), TransitionColors(),
	Hover(BgColor(TokenSurfaceTint)),
	FocusVisible(OutlineNone(), Shadow(focusRing)),
	Disabled(CursorNotAllowed(), Opacity(Number(0.5))),
}

// fieldLook is the look of the format select and the channel inputs.
var fieldLook = []ApplyProp{
	H(8), MinW(0), Border(), BorderColor(TokenEdge), RoundedSm(), BgColor(TokenSurface),
	TextColor(TokenInk), TextXs(), OutlineNone(),
	Focus(BorderColor(TokenPaletteHalo), Shadow(focusRing)),
}

// recipe is the colour picker's default look.
var recipe = NewRecipe("color-picker",
	RecipeBase(
		RootStyle(
			InlineGrid(), Gap(2), JustifyItemsStart(), TextSm(),
			CssData(SelectorParam("disabled"), Opacity(Number(0.6))),
		),
		PartStyle(partLabel, FontMedium(), TextColor(TokenInk)),
		PartStyle(partNativeInput, H(10), W(14), CssP(1), Border(), BorderColor(TokenEdge), RoundedMd(), BgColor(TokenSurface), CursorPointer(), hiddenWhileHidden),
		PartStyle(partTrigger,
			append(buttonLook, Gap(2), H(10), Px(2), Disabled(CursorNotAllowed()), hiddenWhileHidden)...,
		),
		PartStyle(partTriggerSwatch, append(swatchLook, In(SelectorParam(".gomix-color-picker__controls"), W(8), H(8)))...),
		PartStyle(partValueText, FontMono(), TabularNums()),
		PartStyle(partContent,
			Grid(), Gap(3), CssP(3), W(64), MaxWFull(),
			Border(), BorderColor(TokenEdge), RoundedLg(), BgColor(TokenSurface), TextColor(TokenInk), ShadowLg(),
			hiddenWhileHidden, closedPopover,
		),
		PartStyle(partArea, Relative(), H(40), RoundedMd(), CursorCrosshair(), TouchNone(), Shadow(hairline)),
		PartStyle(partAreaThumb, thumbLook...),
		PartStyle(partControls, Flex(), ItemsCenter(), Gap(2)),
		PartStyle(partEyeDropper, append(buttonLook, W(8), H(8), hiddenWhileHidden)...),
		PartStyle(partSliders, Grid(), Gap(2), Grow(), MinW(0)),
		PartStyle(partChannelSlider,
			Relative(), H(3), roundedPill, CursorPointer(), TouchNone(),
			Is(SelectorParam("[data-channel=alpha]"), Bg(checkerboard), BgSize(checkerboardTile)),
			hiddenWhileHidden,
		),
		PartStyle(partChannelTrack, Absolute(), Inset(0), roundedPill, Shadow(hairline)),
		PartStyle(partChannelThumb, append(thumbLook, TopBy(Percent(50)))...),
		PartStyle(partChannels, Flex(), ItemsStart(), Gap(2)),
		PartStyle(partFormatSelect, append(fieldLook, FlexNone(), Px(1), CursorPointer())...),
		PartStyle(partChannelGroup, Flex(), Gap(1), Grow(), MinW(0), hiddenWhileHidden),
		PartStyle(partChannelField, Flex(), FlexColReverse(), ItemsCenter(), Gap(1), Grow(), MinW(0), hiddenWhileHidden),
		PartStyle(partChannelInput, append(fieldLook, WFull(), Px(1), TextCenter(), TabularNums())...),
		PartStyle(partChannelLabel, TextXs(), TextColor(TokenInkSoft)),
		PartStyle(partSwatchGroup, Flex(), FlexWrap(), Gap(2)),
		PartStyle(partSwatchTrigger,
			Flex(), CssP(0), Border(Number(0)), BgTransparent(), RoundedSm(), CursorPointer(),
			FocusVisible(OutlineNone(), Shadow(focusRing)),
			Is(SelectorParam("[aria-pressed=true]"), Shadow(focusRing)),
		),
		PartStyle(partSwatch, append(swatchLook, W(6), H(6))...),
	),

	RecipeVariant(KeySize, string(SizeSm), PartStyle(partContent, W(56)), PartStyle(partArea, H(32))),
	RecipeVariant(KeySize, string(SizeMd), PartStyle(partContent, W(64)), PartStyle(partArea, H(40))),
	RecipeVariant(KeySize, string(SizeLg), PartStyle(partContent, W(72)), PartStyle(partArea, H(48))),

	RecipeDefault(KeySize, string(SizeMd)),
)
