package component

func init() {
	Register(ComponentPage{
		Name:        "Bleed",
		Summary:     "Content that breaks out of its container's padding with negative margins.",
		AlsoKnownAs: []string{"Full bleed", "Negative margin"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicBleed),
			Demonstrate("Vertical", verticalBleed),
			Demonstrate("One side", bleedOneSide),
		},
		Parts: []AnatomyPart{
			Anatomy("Bleed", "div", "Reaches past its container's padding by the units it is given."),
		},
		Accessibility: []string{
			"Bleed changes only where content is drawn; it adds no role.",
		},
	})
}

func basicBleed() IsComponent {
	return Box(
		Stack(
			Bleed(layoutTile("Cover image, edge to edge")).Inline(6),
			Text("A field guide to coastal birds"),
		).Gap(4),
	).Style(Px(6), Py(6), Border(), BorderColor(TokenBorder), RoundedLg())
}

func verticalBleed() IsComponent {
	return Box(
		Bleed(layoutTile("Reaches the top and bottom")).Block(6),
	).Style(Px(6), Py(6), Border(), BorderColor(TokenBorder), RoundedLg())
}

func bleedOneSide() IsComponent {
	return Box(
		Bleed(layoutTile("Reaches the start side and the top")).InlineStart(6).BlockStart(6),
	).Style(Px(6), Py(6), Border(), BorderColor(TokenBorder), RoundedLg())
}
