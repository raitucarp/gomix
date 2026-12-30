package hover_card

// recipe is the hover card's default look. Apps can extend it.
var recipe = NewRecipe("hover-card",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partTrigger,
			TextColor(TokenPaletteInk), FontMedium(), Underline(), UnderlineOffset(4),
			Hover(TextColor(TokenPaletteSurfaceStrong)),
			FocusVisible(OutlineColor(TokenPaletteHalo)),
		),
		PartStyle(partPositioner,
			Border(Number(0)), CssP(2), BgTransparent(), TextColor(TokenInk), OverflowVisible(), InsetAuto(),
			TransitionOpacity(), Duration(150),
			Starting(Open(Opacity(Number(0)))),
		),
		PartStyle(partContent,
			Relative(), Flex(), FlexCol(), Gap(3), CssP(4),
			BgColor(TokenSurfaceCard), Border(), BorderColor(TokenEdge), RoundedLg(), ShadowLg(),
			TextSm(), TextColor(TokenInk),
		),
	),

	RecipeVariant(KeySize, string(SizeXs), PartStyle(partContent, W(48))),
	RecipeVariant(KeySize, string(SizeSm), PartStyle(partContent, W(64))),
	RecipeVariant(KeySize, string(SizeMd), PartStyle(partContent, W(80))),
	RecipeVariant(KeySize, string(SizeLg), PartStyle(partContent, W(96))),

	RecipeDefault(KeySize, string(SizeMd)),
)
