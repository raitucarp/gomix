package breadcrumb

// recipe is the breadcrumb's default look. Apps can extend it.
var recipe = NewRecipe("breadcrumb",
	RecipeBase(
		PartStyle(partList, Flex(), FlexWrap(), ItemsCenter(), ListNone(), Ps(0), My(0)),
		PartStyle(partItem, InlineFlex(), ItemsCenter()),
		PartStyle(partLink,
			InlineFlex(), ItemsCenter(), RoundedSm(), NoUnderline(),
			TransitionColors(), Duration(150),
			FocusVisible(OutlineColor(TokenPaletteFocusRing)),
		),
		PartStyle(partCurrentLink, InlineFlex(), ItemsCenter(), TextColor(TokenFg), FontMedium()),
		PartStyle(partSeparator, InlineFlex(), ItemsCenter(), TextColor(TokenFgSubtle)),
		PartStyle(partEllipsis, InlineFlex(), ItemsCenter(), JustifyCenter(), TextColor(TokenFgMuted)),
	),

	RecipeVariant(KeyVariant, string(Plain),
		PartStyle(partLink, TextColor(TokenFgMuted), Hover(TextColor(TokenFg))),
	),
	RecipeVariant(KeyVariant, string(Underlined),
		PartStyle(partLink, TextColor(TokenPaletteFg), Underline(), UnderlineOffset(2), Hover(TextColor(TokenFg))),
	),

	RecipeVariant(KeySize, string(SizeSm),
		PartStyle(partList, Gap(1), TextXs()),
		PartStyle(partLink, Gap(1)),
	),
	RecipeVariant(KeySize, string(SizeMd),
		PartStyle(partList, Gap(2), TextSm()),
		PartStyle(partLink, Gap(1)),
	),
	RecipeVariant(KeySize, string(SizeLg),
		PartStyle(partList, Gap(3), TextBase()),
		PartStyle(partLink, Gap(2)),
	),

	RecipeDefault(KeyVariant, string(Plain)),
	RecipeDefault(KeySize, string(SizeMd)),
)
