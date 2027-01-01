package table

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a table.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a table of its parts: a Caption, a Header, Bodies and a
// Footer. Any component that renders a table part, such as a colgroup,
// works too.
func Root(children ...components.IsComponent) *RootComponent {
	table := &RootComponent{element: element.Table().Element()}
	recipe.Part(table.element, ui.RootPart)
	for _, child := range children {
		table.element.Children(child.Element())
	}
	return table
}

// Variant sets the table's look.
func (table *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(table.element, ui.KeyVariant, string(variant))
	return table
}

// Size sets the space around each cell's content.
func (table *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(table.element, ui.KeySize, string(size))
	return table
}

// Striped tints every other row of the bodies.
func (table *RootComponent) Striped() *RootComponent {
	recipe.Set(table.element, keyStriped, on)
	return table
}

// Interactive highlights the body row under the pointer.
func (table *RootComponent) Interactive() *RootComponent {
	recipe.Set(table.element, keyInteractive, on)
	return table
}

// StickyHeader keeps the header row in view while the rows scroll, inside
// a ScrollArea or the page.
func (table *RootComponent) StickyHeader() *RootComponent {
	recipe.Set(table.element, keyStickyHeader, on)
	return table
}

// ColumnBorder draws a line between columns.
func (table *RootComponent) ColumnBorder() *RootComponent {
	recipe.Set(table.element, keyColumnBorder, on)
	return table
}

// Palette sets the colour of selected rows.
func (table *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(table.element, palette)
	return table
}

// Element returns the table's element.
func (table *RootComponent) Element() *element.HtmlElement { return table.element }

// Component returns the table for utility styles.
func (table *RootComponent) Component() *components.Comp { return &components.Comp{El: table.element} }
