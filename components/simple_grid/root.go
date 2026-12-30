package simple_grid

// RootComponent is a simple grid.
type RootComponent struct {
	element *HtmlElement
}

// Root renders children in a grid of equal columns.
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

// MinChildWidth makes as many columns as fit, each at least width wide,
// as in MinChildWidth(Rem(12)). On a narrower screen there are fewer
// columns, down to one.
func (grid *RootComponent) MinChildWidth(width Value) *RootComponent {
	grid.element.Style(GridColsAutoFit(width))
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
