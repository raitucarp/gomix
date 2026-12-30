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
		layoutTile("Plan"), layoutTile("Design"), layoutTile("Build"), layoutTile("Ship"),
	).Columns(2).Gap(4)
}

func simpleGridMinChildWidth() IsComponent {
	return SimpleGrid(
		layoutTile("Oslo"), layoutTile("Lisbon"), layoutTile("Kyoto"),
		layoutTile("Lima"), layoutTile("Nairobi"), layoutTile("Hobart"),
	).MinChildWidth(Rem(9)).Gap(3)
}

func simpleGridGaps() IsComponent {
	return SimpleGrid(
		layoutTile("1"), layoutTile("2"), layoutTile("3"),
		layoutTile("4"), layoutTile("5"), layoutTile("6"),
	).Columns(3).ColumnGap(8).RowGap(2)
}
