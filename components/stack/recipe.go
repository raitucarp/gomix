package stack

// recipe is the stack's default look. Apps can extend it.
var recipe = NewRecipe("stack",
	RecipeBase(
		RootStyle(Flex(), Gap(2)),
		PartStyle(partSeparator,
			M(0), Border(Number(0)), BorderSolid(), BorderColor(TokenBorder), SelfStretch(),
		),
	),

	RecipeVariant(keyDirection, string(DirectionColumn),
		RootStyle(FlexCol()),
		PartStyle(partSeparator, BorderT()),
	),
	RecipeVariant(keyDirection, string(DirectionRow),
		RootStyle(FlexRow()),
		PartStyle(partSeparator, BorderS()),
	),
	RecipeVariant(keyDirection, string(DirectionColumnReverse),
		RootStyle(FlexColReverse()),
		PartStyle(partSeparator, BorderT()),
	),
	RecipeVariant(keyDirection, string(DirectionRowReverse),
		RootStyle(FlexRowReverse()),
		PartStyle(partSeparator, BorderS()),
	),

	RecipeVariant(keyAlign, string(AlignStart), RootStyle(ItemsStart())),
	RecipeVariant(keyAlign, string(AlignCenter), RootStyle(ItemsCenter())),
	RecipeVariant(keyAlign, string(AlignEnd), RootStyle(ItemsEnd())),
	RecipeVariant(keyAlign, string(AlignStretch), RootStyle(ItemsStretch())),
	RecipeVariant(keyAlign, string(AlignBaseline), RootStyle(ItemsBaseline())),

	RecipeVariant(keyJustify, string(Start), RootStyle(JustifyStart())),
	RecipeVariant(keyJustify, string(Center), RootStyle(JustifyCenter())),
	RecipeVariant(keyJustify, string(End), RootStyle(JustifyEnd())),
	RecipeVariant(keyJustify, string(Between), RootStyle(JustifyBetween())),
	RecipeVariant(keyJustify, string(Around), RootStyle(JustifyAround())),
	RecipeVariant(keyJustify, string(Evenly), RootStyle(JustifyEvenly())),

	RecipeDefault(keyDirection, string(DirectionColumn)),
)
