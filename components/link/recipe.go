package link

// recipe is the link's default look: the palette's text colour, with an
// underline set clear of the letters.
var recipe = NewRecipe("link",
	RecipeBase(
		RootStyle(
			TextColor(TokenPaletteFg), UnderlineOffset(3), CursorPointer(), RoundedXs(),
			TransitionColors(),
			FocusVisible(Outline(Literal("2px")), OutlineSolid(), OutlineColor(TokenPaletteFocusRing), OutlineOffset(Literal("2px"))),
			StateCurrent(FontSemibold()),
		),
		PartStyle(partExternalIndicator, InlineBlock(), Ms(1), AlignMiddle()),
		// OverflowHidden repairs SrOnly, which sets overflow to an invalid value.
		PartStyle(partExternalHint, SrOnly(), OverflowHidden()),
	),

	RecipeVariant(KeyVariant, string(Plain),
		RootStyle(NoUnderline(), Hover(Underline())),
	),
	RecipeVariant(KeyVariant, string(Underlined),
		RootStyle(Underline(), DecorColorBy(TokenPaletteBorder), Hover(DecorColorBy(Literal("currentColor")))),
	),

	RecipeDefault(KeyVariant, string(Plain)),
)
