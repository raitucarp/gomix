package statistic

// recipe is the statistic's default look. Apps can extend it.
var recipe = NewRecipe("statistic",
	RecipeBase(
		RootStyle(Flex(), FlexCol(), Gap(1), Relative(), Grow(), M(0)),
		PartStyle(partLabel, Flex(), ItemsCenter(), Gap(1), TextColor(TokenFgMuted), TextSm()),
		PartStyle(partValueText,
			Flex(), ItemsBaseline(), Gap(1), M(0), FontSemibold(), TabularNums(),
			TextColor(TokenFg), LeadingNone(),
		),
		PartStyle(partValueUnit, TextColor(TokenFgMuted), FontNormal(), TextSm()),
		PartStyle(partHelpText, Flex(), ItemsCenter(), Gap(1), M(0), TextColor(TokenFgMuted), TextXs()),
		PartStyle(partIndicator,
			InlineFlex(), ItemsCenter(), GapBy(Rem(0.125)), FontMedium(), TextColor(TokenPaletteFg),
		),
	),

	RecipeVariant(KeySize, string(SizeSm), PartStyle(partValueText, TextXl())),
	RecipeVariant(KeySize, string(SizeMd), PartStyle(partValueText, Text2xl())),
	RecipeVariant(KeySize, string(SizeLg), PartStyle(partValueText, Text3xl())),

	RecipeDefault(KeySize, string(SizeMd)),
)
