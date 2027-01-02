package data_grid

import (
	"strconv"
	"time"

	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/components/field"
	"github.com/raitucarp/gomix/components/form"
	"github.com/raitucarp/gomix/components/input"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/native_select"
	"github.com/raitucarp/gomix/element"
)

// filterDelay is how long the grid waits after the last key press before
// it filters, so typing a word asks the server once.
const filterDelay = 400 * time.Millisecond

// filters draws the filter form, a search landmark with a field for each
// filterable column, or nil when no column is. It keeps the sort and the
// page size and starts again from the first page. Without JavaScript it
// is a plain GET form sent with its button; with htmx it filters as the
// reader types.
func (grid *Grid[Row]) filters(state State) *form.RootComponent {
	var fields []components.IsComponent
	for _, column := range grid.columns {
		if column.filterable {
			fields = append(fields, grid.filterField(column, state.Filter(column)))
		}
	}
	if len(fields) == 0 {
		return nil
	}
	if state.SortColumn != "" {
		fields = append(fields,
			hidden(parameter(grid.name, sortParameter), state.SortColumn),
			hidden(parameter(grid.name, directionParameter), string(state.Direction)),
		)
	}
	fields = append(fields,
		hidden(parameter(grid.name, sizeParameter), strconv.Itoa(state.PageSize)),
		button.Root(element.Translation(messages.Messages.ApplyFilters())).Type(button.TypeSubmit).VariantOutline(),
	)

	filters := form.Root(fields...).MethodGet()
	recipe.Part(filters.Element(), partFilters)
	filters.Element().RoleSearch()
	if grid.address != "" {
		filters.Action(grid.address)
		htmx.Htmx(filters).Get(grid.address).PushURL().TriggerWith(
			htmx.On(htmx.Submit),
			htmx.On(htmx.Input).Changed().Delay(filterDelay),
			htmx.On(htmx.Change),
		)
	}
	return filters
}

// filterField draws the field that filters column, holding filter.
func (grid *Grid[Row]) filterField(column *Column[Row], filter string) *field.RootComponent {
	name := filterParameter(grid.name, column.key)
	identifier := element.ElementIdentifier(name)
	var control components.IsComponent
	switch column.kind {
	case KindBadge:
		options := []components.IsComponent{native_select.Option("", column.heading())}
		for _, value := range column.options {
			options = append(options, native_select.Option(value, element.Text(value)))
		}
		control = native_select.Root(options...).Name(name).DefaultValue(filter).Id(identifier)
	case KindNumber:
		control = input.Root().Type(input.TypeNumber).Name(name).Value(filter).Id(identifier)
	case KindDate:
		control = input.Root().Type(input.TypeDate).Name(name).Value(filter).Id(identifier)
	default:
		control = input.Root().Type(input.TypeSearch).Name(name).Value(filter).Id(identifier)
	}
	return field.Root(field.Label(element.Translation(messages.Messages.FilterBy(column.name()))), control).Id(identifier)
}

// hidden is a hidden input carrying a value the form sends as it is.
func hidden(name string, value string) *element.HtmlElement {
	return element.Input().Type(element.HiddenInputType).Name(name).Value(value).Element()
}
