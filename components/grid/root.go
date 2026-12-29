package grid

// RootComponent is a grid.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a grid of children: GridItems, or any component.
func Root(children ...IsComponent) *RootComponent {
	grid := &RootComponent{element: Div().Element()}
	recipe.Part(grid.element, RootPart)
	for _, child := range children {
		grid.element.Children(child.Element())
	}
	return grid
}

// Columns makes count equal columns.
func (grid *RootComponent) Columns(count int) *RootComponent {
	grid.element.Style(GridCols(count))
	return grid
}

// Rows makes count equal rows.
func (grid *RootComponent) Rows(count int) *RootComponent {
	grid.element.Style(GridRows(count))
	return grid
}

// TemplateColumns sets the column tracks, as in
// TemplateColumns(Literal("200px 1fr")).
func (grid *RootComponent) TemplateColumns(tracks Value) *RootComponent {
	grid.element.Style(GridColsBy(tracks))
	return grid
}

// TemplateRows sets the row tracks.
func (grid *RootComponent) TemplateRows(tracks Value) *RootComponent {
	grid.element.Style(GridRowsBy(tracks))
	return grid
}

// AutoFlow sets how children without a track are placed.
func (grid *RootComponent) AutoFlow(flow AutoFlow) *RootComponent {
	recipe.Set(grid.element, keyAutoFlow, string(flow))
	return grid
}

// Align places each child inside its cell.
func (grid *RootComponent) Align(align Align) *RootComponent {
	recipe.Set(grid.element, keyAlign, string(align))
	return grid
}

// Inline makes the grid flow inside a line of text, as wide as its
// children. It renders a span, which a paragraph may hold, so give it
// text and other inline children only.
func (grid *RootComponent) Inline() *RootComponent {
	grid.element.ChangeTagName("span")
	recipe.Set(grid.element, keyInline, "true")
	return grid
}

// Gap sets the space between cells, in spacing units.
func (grid *RootComponent) Gap(units int) *RootComponent {
	grid.element.Style(Gap(units))
	return grid
}

// ColumnGap sets the space between columns, in spacing units.
func (grid *RootComponent) ColumnGap(units int) *RootComponent {
	grid.element.Style(GapX(units))
	return grid
}

// RowGap sets the space between rows, in spacing units.
func (grid *RootComponent) RowGap(units int) *RootComponent {
	grid.element.Style(GapY(units))
	return grid
}

// Element returns the grid's element.
func (grid *RootComponent) Element() *HtmlElement { return grid.element }

// Component returns the grid for utility styles.
func (grid *RootComponent) Component() *Comp { return &Comp{El: grid.element} }
