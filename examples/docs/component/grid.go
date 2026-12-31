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
		LayoutTile("1"), LayoutTile("2"), LayoutTile("3"),
		LayoutTile("4"), LayoutTile("5"), LayoutTile("6"),
	).Columns(3).Gap(4)
}

func gridColumnSpan() IsComponent {
	return Grid(
		GridItem(LayoutTile("Header")).ColumnSpanFull(),
		GridItem(LayoutTile("Sidebar")),
		GridItem(LayoutTile("Content")).ColumnSpan(3),
		GridItem(LayoutTile("Footer")).ColumnSpanFull(),
	).Columns(4).Gap(3)
}

func gridRowSpan() IsComponent {
	return Grid(
		GridItem(LayoutTile("Featured").Style(HFull())).RowSpan(2),
		LayoutTile("Second"), LayoutTile("Third"),
		LayoutTile("Fourth"), LayoutTile("Fifth"),
	).Columns(3).Gap(3)
}

func gridLines() IsComponent {
	return Grid(
		GridItem(LayoutTile("From line 2 to 4")).ColumnStart(2).ColumnEnd(4),
		GridItem(LayoutTile("From line 1")).ColumnStart(1),
	).Columns(4).Gap(3)
}

func gridDenseFlow() IsComponent {
	return Grid(
		LayoutTile("1"),
		GridItem(LayoutTile("2 wide")).ColumnSpan(2),
		GridItem(LayoutTile("3 wide")).ColumnSpan(2),
		LayoutTile("4"),
		LayoutTile("5"),
	).Columns(3).Gap(3).AutoFlowDense()
}
