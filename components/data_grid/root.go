package data_grid

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/table"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a rendered data grid: its filter form, its table and
// its footer with the count of rows and the pages.
type RootComponent struct {
	element *element.HtmlElement
	table   *table.RootComponent
}

// Variant sets the look of the grid's table.
func (grid *RootComponent) Variant(variant Variant) *RootComponent {
	grid.table.Variant(variant)
	return grid
}

// Size sets the space around each cell's content.
func (grid *RootComponent) Size(size Size) *RootComponent {
	grid.table.Size(size)
	return grid
}

// Striped tints every other row.
func (grid *RootComponent) Striped() *RootComponent {
	grid.table.Striped()
	return grid
}

// Interactive highlights the row under the pointer.
func (grid *RootComponent) Interactive() *RootComponent {
	grid.table.Interactive()
	return grid
}

// Palette sets the colour of the focus rings and the current page.
func (grid *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(grid.element, palette)
	return grid
}

// Element returns the grid's element.
func (grid *RootComponent) Element() *element.HtmlElement { return grid.element }

// Component returns the grid for utility styles.
func (grid *RootComponent) Component() *components.Comp { return &components.Comp{El: grid.element} }
