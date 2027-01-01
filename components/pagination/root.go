package pagination

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a pagination: a navigation landmark holding the page
// controls.
type RootComponent struct {
	element       *element.HtmlElement
	count         int
	pageSize      int
	page          int
	siblingCount  int
	boundaryCount int
	linkTo        func(page int) string
	compact       bool
}

// Root renders the pagination of count items, ten to a page, on the first
// page.
func Root(count int) *RootComponent {
	element := element.Nav().Element()
	recipe.Part(element, ui.RootPart)
	element.AriaTranslation("label", messages.Messages.Pagination())
	pagination := &RootComponent{element: element, count: count, pageSize: 10, page: 1, siblingCount: 1, boundaryCount: 1}
	pagination.arrange()
	return pagination
}

// totalPages is the number of pages, at least one.
func (pagination *RootComponent) totalPages() int {
	if pagination.pageSize < 1 || pagination.count < 1 {
		return 1
	}
	return (pagination.count + pagination.pageSize - 1) / pagination.pageSize
}

// currentPage is the page shown, within the pages there are.
func (pagination *RootComponent) currentPage() int {
	return max(1, min(pagination.page, pagination.totalPages()))
}

// PageSize sets how many items a page holds.
func (pagination *RootComponent) PageSize(size int) *RootComponent {
	pagination.pageSize = size
	pagination.arrange()
	return pagination
}

// Page sets the current page, counted from one.
func (pagination *RootComponent) Page(page int) *RootComponent {
	pagination.page = page
	pagination.arrange()
	return pagination
}

// SiblingCount sets how many pages are shown on each side of the current
// page; one by default.
func (pagination *RootComponent) SiblingCount(count int) *RootComponent {
	pagination.siblingCount = max(0, count)
	pagination.arrange()
	return pagination
}

// BoundaryCount sets how many pages are shown at each end; one by default.
func (pagination *RootComponent) BoundaryCount(count int) *RootComponent {
	pagination.boundaryCount = max(1, count)
	pagination.arrange()
	return pagination
}

// LinkTo makes every page a link to the address address returns for it, so
// paging is a plain page load and needs no script.
func (pagination *RootComponent) LinkTo(address func(page int) string) *RootComponent {
	pagination.linkTo = address
	pagination.arrange()
	return pagination
}

// Compact shows only the previous and next controls around a "Page 3 of
// 12" text, for narrow spaces.
func (pagination *RootComponent) Compact() *RootComponent {
	pagination.compact = true
	pagination.arrange()
	return pagination
}

// Label names the navigation landmark for assistive technology; it is
// "Pagination" by default.
func (pagination *RootComponent) Label(label string) *RootComponent {
	pagination.element.Aria("label", label)
	return pagination
}

// Variant sets how the current page stands out.
func (pagination *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(pagination.element, ui.KeyVariant, string(variant))
	return pagination
}

// Size sets the pagination's size.
func (pagination *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(pagination.element, ui.KeySize, string(size))
	return pagination
}

// Palette sets the colours of the current page and the focus ring.
func (pagination *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(pagination.element, palette)
	return pagination
}

// Element returns the pagination's element.
func (pagination *RootComponent) Element() *element.HtmlElement { return pagination.element }

// Component returns the pagination for utility styles.
func (pagination *RootComponent) Component() *components.Comp {
	return &components.Comp{El: pagination.element}
}
