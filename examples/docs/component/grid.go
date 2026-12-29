package component

func init() {
	Register(ComponentPage{
		Name:        "Grid",
		Summary:     "A CSS grid of children, with columns, rows, gaps and flow as options, and items that span tracks.",
		AlsoKnownAs: []string{"Grid layout"},
		Examples: []Demonstration{
			Demonstrate("Columns", gridColumns),
			Demonstrate("Spanning columns", gridColumnSpan),
			Demonstrate("Spanning rows", gridRowSpan),
			Demonstrate("Starting at a line", gridLines),
			Demonstrate("Dense flow", gridDenseFlow),
		},
		Parts: []AnatomyPart{
			Anatomy("Grid", "div", "Lays its children out on grid tracks."),
			Anatomy("GridItem", "div", "A child placed on given tracks: spans and start or end lines."),
		},
		Accessibility: []string{
			"Grid placement changes only where children appear; screen readers and the Tab key follow the source order, so keep it meaningful.",
		},
	})
}

func gridColumns() IsComponent {
	return Grid(
		layoutTile("1"), layoutTile("2"), layoutTile("3"),
		layoutTile("4"), layoutTile("5"), layoutTile("6"),
	).Columns(3).Gap(4)
}

func gridColumnSpan() IsComponent {
	return Grid(
		GridItem(layoutTile("Header")).ColumnSpanFull(),
		GridItem(layoutTile("Sidebar")),
		GridItem(layoutTile("Content")).ColumnSpan(3),
		GridItem(layoutTile("Footer")).ColumnSpanFull(),
	).Columns(4).Gap(3)
}

func gridRowSpan() IsComponent {
	return Grid(
		GridItem(layoutTile("Featured").Style(HFull())).RowSpan(2),
		layoutTile("Second"), layoutTile("Third"),
		layoutTile("Fourth"), layoutTile("Fifth"),
	).Columns(3).Gap(3)
}

func gridLines() IsComponent {
	return Grid(
		GridItem(layoutTile("From line 2 to 4")).ColumnStart(2).ColumnEnd(4),
		GridItem(layoutTile("From line 1")).ColumnStart(1),
	).Columns(4).Gap(3)
}

func gridDenseFlow() IsComponent {
	return Grid(
		layoutTile("1"),
		GridItem(layoutTile("2 wide")).ColumnSpan(2),
		GridItem(layoutTile("3 wide")).ColumnSpan(2),
		layoutTile("4"),
		layoutTile("5"),
	).Columns(3).Gap(3).AutoFlowDense()
}
