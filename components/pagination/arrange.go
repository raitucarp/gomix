package pagination

import "strconv"

// arrange renders the controls for the current options: links when LinkTo
// is set, otherwise buttons driven by the browser behaviour.
func (pagination *RootComponent) arrange() {
	node := pagination.element.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	pagination.element.RemoveAttribute("x-data")
	pagination.element.RemoveAttribute("x-modelable")

	list := Ul().Element()
	recipe.Part(list, partList)
	pagination.element.Children(list)

	page, total := pagination.currentPage(), pagination.totalPages()
	if pagination.linkTo == nil {
		AttachData(pagination.element, paginationData, paginationOptions{
			Page: page, TotalPages: total, SiblingCount: pagination.siblingCount, BoundaryCount: pagination.boundaryCount,
		})
		Controllable(pagination.element, "page")
	}

	list.Children(Li(pagination.trigger(partPrevTrigger, page-1, page <= 1, GlyphChevronLeft, "Previous page", previousBinding)))
	if pagination.compact {
		list.Children(Li(pagination.pageText(page, total)))
	} else {
		for slot, entry := range pageRange(page, total, pagination.siblingCount, pagination.boundaryCount) {
			list.Children(pagination.slot(slot, entry, page))
		}
	}
	list.Children(Li(pagination.trigger(partNextTrigger, page+1, page >= total, GlyphChevronRight, "Next page", nextBinding)))
}

// trigger renders the previous or next control, which goes to target and
// is disabled at the end of the pages.
func (pagination *RootComponent) trigger(part string, target int, disabled bool, glyph GlyphName, label string, binding ComponentBinding) *HtmlElement {
	element := pagination.control(target, disabled)
	recipe.Part(element, part)
	element.Aria("label", label)
	element.Children(GlyphRender(glyph))
	if pagination.linkTo == nil {
		AttachBinding(element, binding)
	}
	return element
}

// slot renders one entry of the page range: a page, or an ellipsis. In a
// pagination without links each slot holds both, showing the one its
// entry needs, so the browser behaviour can turn one into the other.
func (pagination *RootComponent) slot(slot int, entry int, page int) *HtmlElement {
	item := Li().Element()
	if pagination.linkTo != nil {
		if entry == ellipsis {
			return item.Children(newEllipsis())
		}
		return item.Children(pagination.pageItem(entry, page))
	}

	button, dots := pagination.pageItem(entry, page), newEllipsis()
	for _, element := range []*HtmlElement{button, dots} {
		element.AddAttribute("data-slot", strconv.Itoa(slot))
	}
	AttachBinding(button, pageBinding)
	AttachBinding(dots, ellipsisBinding)
	if entry == ellipsis {
		button.AddAttributeBool("hidden")
	} else {
		dots.AddAttributeBool("hidden")
	}
	return item.Children(button, dots)
}

// pageItem renders the control of page entry, marked when it is the
// current page.
func (pagination *RootComponent) pageItem(entry int, page int) *HtmlElement {
	element := pagination.control(entry, false)
	recipe.Part(element, partItem)
	if entry == ellipsis {
		return element
	}
	element.Aria("label", "Page "+strconv.Itoa(entry))
	element.Children(Text(strconv.Itoa(entry)))
	if entry == page {
		element.Aria("current", "page")
	}
	return element
}

// control renders a link to page, or a button when there are no links. A
// disabled link has no address, so it is neither followed nor focused.
func (pagination *RootComponent) control(page int, disabled bool) *HtmlElement {
	if pagination.linkTo == nil {
		element := Button().Element()
		element.AddAttribute("type", "button")
		if disabled {
			element.AddAttributeBool("disabled")
		}
		return element
	}
	element := A().Element()
	if disabled {
		element.Role("link")
		element.Aria("disabled", "true")
	} else {
		element.AddAttribute("href", pagination.linkTo(page))
	}
	return element
}

// pageText renders "Page 3 of 12".
func (pagination *RootComponent) pageText(page int, total int) *HtmlElement {
	element := Span(Text("Page " + strconv.Itoa(page) + " of " + strconv.Itoa(total))).Element()
	recipe.Part(element, partPageText)
	element.Aria("live", "polite")
	if pagination.linkTo == nil {
		AttachBinding(element, pageTextBinding)
	}
	return element
}

// newEllipsis renders the mark standing for left-out pages, hidden from
// assistive technology.
func newEllipsis() *HtmlElement {
	element := Span(GlyphRender(GlyphMore)).Element()
	recipe.Part(element, partEllipsis)
	element.Aria("hidden", "true")
	return element
}
