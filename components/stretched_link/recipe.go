package stretched_link

// recipe spreads the stretched link over its box and lifts the box's other
// controls above it. The box shows the focus ring when the link is
// focused, since the link covers it.
var recipe = NewRecipe("stretched-link",
	RecipeBase(
		RootStyle(
			Static(), TextInherit(), NoUnderline(), OutlineNone(),
			Before(Content(Literal(`""`)), Absolute(), Inset(0), Z(0), CursorPointer()),
			In(SelectorParam(".gomix-stretched-link__box:hover"), Underline(), UnderlineOffset(3)),
		),
		PartStyle(partBox,
			Relative(),
			AllDescendants(Is(SelectorParam(interactive), Relative(), Z(1))),
			Has(SelectorParam(".gomix-stretched-link:focus-visible"),
				Outline(Literal("2px")), OutlineSolid(), OutlineColor(TokenFocusRing), OutlineOffset(Literal("2px")),
			),
		),
	),
)
