package component

func init() {
	Register(ComponentPage{
		Name:        "SimpleGrid",
		Summary:     "A grid of equal columns: a fixed number, or as many as fit at a minimum width.",
		AlsoKnownAs: []string{"Auto grid", "Card grid"},
		Examples: []Demonstration{
			Demonstrate("Columns", simpleGridColumns),
			Demonstrate("As many as fit", simpleGridMinChildWidth),
			Demonstrate("Row and column gaps", simpleGridGaps),
		},
		Playground: Play(playedSimpleGrid, nil, Choose("Columns", (*SimpleGridRootComponent).Columns, 1, 2, 3, 6), Choose("Gap", (*SimpleGridRootComponent).Gap, 2, 4, 8)),
		Parts: []AnatomyPart{
			Anatomy("SimpleGrid", "div", "Lays its children out in equal columns."),
		},
		Accessibility: []string{
			"Columns change only where children appear; reading and Tab order follow the source.",
		},
	})
}

func simpleGridColumns() IsComponent {
	return SimpleGrid(
		LayoutTile("Plan"), LayoutTile("Design"), LayoutTile("Build"), LayoutTile("Ship"),
	).Columns(2).Gap(4)
}

func simpleGridMinChildWidth() IsComponent {
	return SimpleGrid(
		LayoutTile("Oslo"), LayoutTile("Lisbon"), LayoutTile("Kyoto"),
		LayoutTile("Lima"), LayoutTile("Nairobi"), LayoutTile("Hobart"),
	).MinChildWidth(Rem(9)).Gap(3)
}

func simpleGridGaps() IsComponent {
	return SimpleGrid(
		LayoutTile("1"), LayoutTile("2"), LayoutTile("3"),
		LayoutTile("4"), LayoutTile("5"), LayoutTile("6"),
	).Columns(3).ColumnGap(8).RowGap(2)
}

// playedSimpleGrid is the grid of the playground.
func playedSimpleGrid() *SimpleGridRootComponent {
	return SimpleGrid(
		LayoutTile("1"), LayoutTile("2"), LayoutTile("3"),
		LayoutTile("4"), LayoutTile("5"), LayoutTile("6"),
	)
}
