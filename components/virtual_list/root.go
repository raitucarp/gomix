package virtual_list

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// The defaults of a list until its options change them.
const (
	defaultRowHeight = 48
	defaultPageSize  = 50
)

// RootComponent is a virtual list.
type RootComponent struct {
	element  *element.HtmlElement
	viewport *element.HtmlElement
	more     *element.HtmlElement
	rows     []*RowComponent
	options  options
}

// Root renders a list whose first page is rows and whose next pages come
// from address. The list is at most 96 spacing units tall; give its
// Component a height of its own to show more or fewer rows.
func Root(address string, rows ...*RowComponent) *RootComponent {
	list := element.Ul().Element()
	recipe.Part(list, partList)
	list.RoleList()
	listBinding.Bind(list)
	for _, row := range rows {
		list.Children(row.element)
	}

	viewport := element.Div(list).Element()
	recipe.Part(viewport, partViewport)
	viewport.RoleRegion()
	viewport.TabIndex(0)
	viewportBinding.Bind(viewport)

	status := element.Span().Element()
	recipe.Part(status, partStatus)
	status.RoleStatus()
	status.AriaLive(element.AriaLivenessPolite)

	root := element.Div(viewport, status).Element()
	recipe.Part(root, ui.RootPart)
	for _, said := range virtualListMessages {
		said.message.Attach(root, said.template)
	}
	virtual := &RootComponent{
		element: root, viewport: viewport, rows: rows,
		options: options{Address: address, RowHeight: defaultRowHeight, PageSize: defaultPageSize, Total: unknownTotal},
	}
	virtual.update()
	return virtual
}

// RowHeight sets the height of every row, in pixels; it is 48 unless set.
func (virtual *RootComponent) RowHeight(pixels int) *RootComponent {
	virtual.options.RowHeight = max(pixels, 1)
	virtual.update()
	return virtual
}

// PageSize sets how many rows each fetch asks for; it is 50 unless set.
func (virtual *RootComponent) PageSize(count int) *RootComponent {
	virtual.options.PageSize = max(count, 1)
	virtual.update()
	return virtual
}

// Total sets how many rows the list has, so the scrollbar is right from
// the start and assistive technology can say how many there are.
func (virtual *RootComponent) Total(count int) *RootComponent {
	virtual.options.Total = max(count, 0)
	virtual.update()
	return virtual
}

// Next links to the page after the first, for pages without JavaScript.
func (virtual *RootComponent) Next(address string) *RootComponent {
	if virtual.more == nil {
		virtual.more = element.A(element.Translation(messages.Messages.LoadMore())).Element()
		recipe.Part(virtual.more, partMore)
		moreBinding.Bind(virtual.more)
		virtual.element.Children(virtual.more)
	}
	virtual.more.AddAttribute("href", address)
	return virtual
}

// Label names the list's region.
func (virtual *RootComponent) Label(text string) *RootComponent {
	virtual.viewport.AddAttribute("aria-label", text)
	return virtual
}

// LabelTranslation names the list's region with a phrase said in the
// page's language.
func (virtual *RootComponent) LabelTranslation(phrase i18n.Phrase) *RootComponent {
	virtual.viewport.AriaLabelTranslation(phrase)
	return virtual
}

// update writes the rows' places and the script's options.
func (virtual *RootComponent) update() {
	for index, row := range virtual.rows {
		row.place(index, virtual.options.Total)
	}
	virtualListData.Attach(virtual.element, virtual.options)
}

// Element returns the list's element.
func (virtual *RootComponent) Element() *element.HtmlElement { return virtual.element }

// Component returns the list for utility styles.
func (virtual *RootComponent) Component() *components.Comp {
	return &components.Comp{El: virtual.element}
}
