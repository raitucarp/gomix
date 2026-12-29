package toolbar

// recipe is the toolbar's default look. Apps can extend it.
var recipe = NewRecipe("toolbar",
	RecipeBase(
		append(controls(
			InlineFlex(), ItemsCenter(), JustifyCenter(), Gap(2), FlexNone(),
			RoundedMd(), Border(Number(0)), BgTransparent(), TextColor(TokenFg),
			FontMedium(), NoUnderline(), CursorPointer(), SelectNone(),
			Hover(BgColor(TokenBgMuted)),
			FocusVisible(OutlineColor(TokenPaletteFocusRing)),
			Aria(SelectorParam("pressed=true"), BgColor(TokenPaletteSubtle), TextColor(TokenPaletteFg)),
			Disabled(Opacity(Number(0.5)), CursorNotAllowed(), BgTransparent()),
		),
			RootStyle(InlineFlex(), FlexWrap(), ItemsCenter(), Gap(1), Px(1), Py(1), RoundedLg()),
			PartStyle(partItem, FocusVisible(OutlineColor(TokenPaletteFocusRing))),
			PartStyle(partGroup, Flex(), ItemsCenter(), Gap(1)),
			PartStyle(partSeparator, SelfStretch(), FlexNone(), BgColor(TokenBorder)),
		)...,
	),

	RecipeVariant(KeyVariant, string(Outline), RootStyle(Border(), BorderColor(TokenBorder))),
	RecipeVariant(KeyVariant, string(Subtle), RootStyle(BgColor(TokenBgSubtle))),
	RecipeVariant(KeyVariant, string(Plain)),

	RecipeVariant(KeySize, string(SizeSm), controls(H(8), MinW(8), Px(2), TextSm())...),
	RecipeVariant(KeySize, string(SizeMd), controls(H(9), MinW(9), Px(3), TextSm())...),
	RecipeVariant(KeySize, string(SizeLg), controls(H(10), MinW(10), Px(4), TextBase())...),

	RecipeVariant(KeyOrientation, string(OrientationHorizontal),
		PartStyle(partSeparator, WPx(), My(1)),
	),
	RecipeVariant(KeyOrientation, string(OrientationVertical),
		RootStyle(Flex(), FlexCol(), ItemsStretch()),
		PartStyle(partGroup, FlexCol(), ItemsStretch()),
		PartStyle(partSeparator, HPx(), Mx(1)),
	),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
	RecipeDefault(KeyOrientation, string(OrientationHorizontal)),
)

// controls styles the toolbar's buttons and links alike.
func controls(props ...ApplyProp) []PartProps {
	return []PartProps{PartStyle(partButton, props...), PartStyle(partLink, props...)}
}
