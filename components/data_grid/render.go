package data_grid

import (
	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/pagination"
	"github.com/raitucarp/gomix/components/table"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// Render draws the grid in state, holding rows, the page's rows, out of
// total rows that pass the filters. Sorting, filtering and paging are
// links and a GET form to the grid's address, so they work without
// JavaScript; with htmx on the page each swaps the grid in place and
// pushes the new address onto the history, as the links and the form
// inherit the grid's boosting, target, selection, swap and indicator.
func (grid *Grid[Row]) Render(state State, rows []Row, total int) *RootComponent {
	tag := element.Div().Element()
	recipe.Part(tag, ui.RootPart)
	tag.Id(element.ElementIdentifier(grid.name))
	rendered := &RootComponent{element: tag, table: grid.table(state, rows)}

	itself := htmx.Selector("#" + grid.name)
	htmx.Htmx(rendered).Inherited().Boost().Target(itself).Select("#" + grid.name).SwapOuterHTML().Indicator(itself)

	if filters := grid.filters(state); filters != nil {
		tag.Children(filters.Element())
	}
	area := table.ScrollArea(rendered.table)
	if grid.caption != "" {
		area.Label(grid.caption)
	}
	tag.Children(area.Element(), grid.footer(state, total))
	return rendered
}

// table draws the rows under the column headings.
func (grid *Grid[Row]) table(state State, rows []Row) *table.RootComponent {
	headings := make([]components.IsComponent, 0, len(grid.columns))
	for _, column := range grid.columns {
		headings = append(headings, grid.heading(column, state))
	}
	body := make([]*table.RowComponent, 0, len(rows))
	for _, row := range rows {
		cells := make([]components.IsComponent, 0, len(grid.columns))
		for _, column := range grid.columns {
			cell := table.Cell(column.render(row))
			if column.kind == KindNumber {
				cell.Numeric()
			}
			cells = append(cells, cell)
		}
		body = append(body, table.Row(cells...))
	}
	if len(rows) == 0 {
		body = append(body, table.Row(table.Cell(element.Translation(messages.Messages.NoResults())).Span(len(grid.columns))))
	}

	parts := []components.IsComponent{}
	if grid.translation != nil {
		parts = append(parts, table.Caption(element.Translation(*grid.translation)).Top())
	} else if grid.caption != "" {
		parts = append(parts, table.Caption(element.Text(grid.caption)).Top())
	}
	parts = append(parts, table.Header(table.Row(headings...)), table.Body(body...))
	return table.Root(parts...)
}

// heading draws a column's header: for a sortable column, a link that
// sorts by it, the other way round when the rows are sorted by it already.
func (grid *Grid[Row]) heading(column *Column[Row], state State) *table.ColumnHeaderComponent {
	if !column.sortable {
		header := table.ColumnHeader(column.heading())
		if column.kind == KindNumber {
			header.Numeric()
		}
		return header
	}
	direction, sorted := Ascending, state.SortColumn == column.key
	if sorted {
		direction = state.Direction.reversed()
	}
	link := element.A(column.heading()).Href(grid.addressOf(state.withSort(column.key, direction))).Element()
	recipe.Part(link, partSortLink)
	link.AriaDescriptionTranslation(messages.Messages.SortBy(column.name()))
	if sorted {
		icon := ui.GlyphChevronUp
		if state.Direction == Descending {
			icon = ui.GlyphChevronDown
		}
		link.Children(glyph.Render(icon))
	}
	header := table.ColumnHeader(link)
	if sorted {
		header.Sort(state.Direction.sort())
	}
	if column.kind == KindNumber {
		header.Numeric()
	}
	return header
}

// footer holds the count of rows shown, announced as it changes, and the
// pages.
func (grid *Grid[Row]) footer(state State, total int) *element.HtmlElement {
	footer := element.Div().Element()
	recipe.Part(footer, partFooter)

	status := element.Div().Element()
	recipe.Part(status, partStatus)
	status.RoleStatus()
	status.AriaLive(element.AriaLivenessPolite)
	if total == 0 {
		status.Children(element.Translation(messages.Messages.NoResults()))
	} else {
		first := state.Offset() + 1
		last := min(state.Offset()+state.PageSize, total)
		status.Children(element.Translation(messages.Messages.ShowingRange(first, last, total)))
	}
	footer.Children(status)

	if total > state.PageSize {
		pages := pagination.Root(total).PageSize(state.PageSize).Page(state.Page).LinkTo(func(page int) string {
			return grid.addressOf(state.withPage(page))
		})
		footer.Children(pages.Element())
	}
	return footer
}
