package link_overlay

// recipe stretches the overlay link over its box and lifts the box's other
// controls above it. The box shows the focus ring when the link is
// focused, since the link covers it.
var recipe = NewRecipe("link-overlay",
	RecipeBase(
		RootStyle(
			Static(), TextInherit(), NoUnderline(), OutlineNone(),
			Before(Content(Literal(`""`)), Absolute(), Inset(0), Z(0), CursorPointer()),
			In(SelectorParam(".gomix-link-overlay__box:hover"), Underline(), UnderlineOffset(3)),
		),
		PartStyle(partBox,
			Relative(),
			AllDescendants(Is(SelectorParam(interactive), Relative(), Z(1))),
			Has(SelectorParam(".gomix-link-overlay:focus-visible"),
				Outline(Literal("2px")), OutlineSolid(), OutlineColor(TokenFocusRing), OutlineOffset(Literal("2px")),
			),
		),
	),
)
