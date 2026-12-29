package blockquote

// recipe is the quotation's default look.
var recipe = NewRecipe("blockquote",
	RecipeBase(
		RootStyle(M(0), Flex(), FlexCol(), Gap(2), Relative()),
		PartStyle(partContent, M(0), TextColor(TokenFg), Leading(7)),
		PartStyle(partCaption, TextSm(), TextColor(TokenFgMuted)),
		PartStyle(partIcon, Size(6), TextColor(TokenPaletteFg)),
	),

	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(Px(5), BorderS(Literal("4px")), BorderColor(TokenPaletteMuted)),
	),
	RecipeVariant(KeyVariant, string(Solid),
		RootStyle(Px(5), BorderS(Literal("4px")), BorderColor(TokenPaletteSolid)),
		PartStyle(partIcon, TextColor(TokenPaletteSolid)),
	),
	RecipeVariant(KeyVariant, string(Plain),
		RootStyle(Px(5)),
		PartStyle(partIcon, TextColor(TokenPaletteSolid)),
	),

	RecipeVariant(keyAlign, string(AlignStart), RootStyle(ItemsStart(), TextStart())),
	RecipeVariant(keyAlign, string(AlignCenter), RootStyle(ItemsCenter(), TextCenter())),
	RecipeVariant(keyAlign, string(AlignEnd), RootStyle(ItemsEnd(), TextEnd())),

	RecipeDefault(KeyVariant, string(Subtle)),
	RecipeDefault(keyAlign, string(AlignStart)),
)
