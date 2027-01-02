package grid

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// RootComponent is a grid.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a grid of children: GridItems, or any component.
func Root(children ...components.IsComponent) *RootComponent {
	grid := &RootComponent{element: element.Div().Element()}
	recipe.Part(grid.element, ui.RootPart)
	for _, child := range children {
		grid.element.Children(child.Element())
	}
	return grid
}

// Columns makes count equal columns.
func (grid *RootComponent) Columns(count int) *RootComponent {
	grid.element.Style(styles.GridCols(count))
	return grid
}

// Rows makes count equal rows.
func (grid *RootComponent) Rows(count int) *RootComponent {
	grid.element.Style(styles.GridRows(count))
	return grid
}

// TemplateColumns sets the column tracks, as in
// TemplateColumns(Px(200), FreeSpace(1)) for a 200px column beside one
// taking the rest of the width.
func (grid *RootComponent) TemplateColumns(track value.GridTrackEntry, more ...value.GridTrackEntry) *RootComponent {
	grid.element.Style(styles.GridColumnTracks(track, more...))
	return grid
}

// TemplateRows sets the row tracks, as in TemplateRows(Auto(),
// FreeSpace(1), Auto()).
func (grid *RootComponent) TemplateRows(track value.GridTrackEntry, more ...value.GridTrackEntry) *RootComponent {
	grid.element.Style(styles.GridRowTracks(track, more...))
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
	grid.element.Style(styles.Gap(units))
	return grid
}

// ColumnGap sets the space between columns, in spacing units.
func (grid *RootComponent) ColumnGap(units int) *RootComponent {
	grid.element.Style(styles.GapX(units))
	return grid
}

// RowGap sets the space between rows, in spacing units.
func (grid *RootComponent) RowGap(units int) *RootComponent {
	grid.element.Style(styles.GapY(units))
	return grid
}

// Element returns the grid's element.
func (grid *RootComponent) Element() *element.HtmlElement { return grid.element }

// Component returns the grid for utility styles.
func (grid *RootComponent) Component() *components.Comp { return &components.Comp{El: grid.element} }
