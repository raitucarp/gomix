package datepicker

// recipe is the date picker's default look; the date inputs and the
// calendar bring their own. Apps can extend it.
var recipe = NewRecipe("date-picker",
	RecipeBase(
		RootStyle(InlineFlex(), FlexCol(), Gap(2)),
		PartStyle(partLabel, TextSm(), FontMedium(), TextColor(TokenFg)),
		PartStyle(partControl, InlineFlex(), ItemsCenter(), Gap(2)),
		PartStyle(partRangeSeparator, TextColor(TokenFgMuted)),
		PartStyle(partTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), RoundedMd(), CursorPointer(),
			Border(), BorderColor(TokenBorder), BgColor(TokenBg), TextColor(TokenFgMuted),
			Hover(BgColor(TokenBgMuted), TextColor(TokenFg)),
			FocusVisible(OutlineSolid(), OutlineOffset(ValuePx(1)), OutlineColor(TokenPaletteFocusRing)),
			Disabled(Opacity(Number(0.5)), CursorNotAllowed()),
		),
		PartStyle(partContent,
			InsetAuto(), Mt(1), CssP(3), Gap(3),
			BgColor(TokenBgPanel), TextColor(TokenFg), Border(), BorderColor(TokenBorder), RoundedLg(), ShadowLg(),
			Is(SelectorParam(":popover-open"), Flex()),
		),
		PartStyle(partPresets, Flex(), FlexCol(), Gap(1), Pe(3), BorderE(), BorderColor(TokenBorder)),
		PartStyle(partPreset,
			Px(3), Py(1), RoundedMd(), TextSm(), TextLeft(), CursorPointer(), BgColor(TokenBgPanel), TextColor(TokenFg),
			Hover(BgColor(TokenBgMuted)),
			Aria(SelectorParam("pressed=true"), BgColor(TokenPaletteSubtle), TextColor(TokenPaletteFg)),
			FocusVisible(OutlineSolid(), OutlineOffset(ValuePx(-1)), OutlineColor(TokenPaletteFocusRing)),
		),
	),

	RecipeVariant(KeySize, string(SizeXs), PartStyle(partTrigger, W(8), H(8))),
	RecipeVariant(KeySize, string(SizeSm), PartStyle(partTrigger, W(9), H(9))),
	RecipeVariant(KeySize, string(SizeMd), PartStyle(partTrigger, W(10), H(10))),
	RecipeVariant(KeySize, string(SizeLg), PartStyle(partTrigger, W(11), H(11))),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
)
