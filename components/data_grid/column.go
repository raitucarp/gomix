package data_grid

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// Column is a column of a grid of Row values: its key in addresses, its
// heading, its kind, and how it draws, compares and filters a row. Make
// one with TextColumn, NumberColumn, DateColumn, BadgeColumn or
// CustomColumn.
type Column[Row any] struct {
	key         string
	label       string
	translation *i18n.Phrase
	kind        Kind
	sortable    bool
	filterable  bool
	options     []string
	palette     func(value string) ui.Palette
	render      func(row Row) components.IsComponent
	compare     func(first Row, second Row) int
	matches     func(row Row, filter string) bool
}

// Key returns the column's key, which names it in addresses and in State.
func (column *Column[Row]) Key() string { return column.key }

// Kind returns what the column holds.
func (column *Column[Row]) Kind() Kind { return column.kind }

// Sortable lets readers sort the rows by the column from its heading.
func (column *Column[Row]) Sortable() *Column[Row] {
	column.sortable = column.compare != nil
	return column
}

// Filterable adds a filter for the column to the grid's filter form.
func (column *Column[Row]) Filterable() *Column[Row] {
	column.filterable = column.matches != nil
	return column
}

// LabelTranslation names the column with a phrase, said in the page's
// language, in place of its label.
func (column *Column[Row]) LabelTranslation(phrase i18n.Phrase) *Column[Row] {
	column.translation = &phrase
	return column
}

// Options sets the values a badge column holds, in the order its filter
// offers them.
func (column *Column[Row]) Options(values ...string) *Column[Row] {
	column.options = values
	return column
}

// Palette colours each badge of a badge column by its value.
func (column *Column[Row]) Palette(palette func(value string) ui.Palette) *Column[Row] {
	column.palette = palette
	return column
}

// heading is the column's name as the page shows it.
func (column *Column[Row]) heading() *element.HtmlElement {
	if column.translation != nil {
		return element.Translation(*column.translation)
	}
	return element.Text(column.label)
}

// name is the column's name where a message needs it as text.
func (column *Column[Row]) name() string {
	if column.translation != nil {
		return column.translation.String()
	}
	return column.label
}
