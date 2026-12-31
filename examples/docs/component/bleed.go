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
		Playground: Play(playedBleed, bleedFrame, Choose("Inline", (*BleedRootComponent).Inline, 2, 4, 6), Choose("Block", (*BleedRootComponent).Block, 2, 4, 6)),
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
			Bleed(LayoutTile("Cover image, edge to edge")).Inline(6),
			Text("A field guide to coastal birds"),
		).Gap(4),
	).Style(Px(6), Py(6), Border(), BorderColor(TokenEdge), RoundedLg())
}

func verticalBleed() IsComponent {
	return Box(
		Bleed(LayoutTile("Reaches the top and bottom")).Block(6),
	).Style(Px(6), Py(6), Border(), BorderColor(TokenEdge), RoundedLg())
}

func bleedOneSide() IsComponent {
	return Box(
		Bleed(LayoutTile("Reaches the start side and the top")).InlineStart(6).BlockStart(6),
	).Style(Px(6), Py(6), Border(), BorderColor(TokenEdge), RoundedLg())
}

// playedBleed is the content of the playground that bleeds.
func playedBleed() *BleedRootComponent {
	return Bleed(LayoutTile("Cover image"))
}

// bleedFrame is the padded card the content bleeds out of.
func bleedFrame(cover *BleedRootComponent) IsComponent {
	return Box(
		Stack(cover, Text("A field guide to coastal birds")).Gap(4),
	).Style(Px(6), Py(6), Border(), BorderColor(TokenEdge), RoundedLg())
}
