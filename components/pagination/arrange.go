package pagination

import (
	"strconv"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// arrange renders the controls for the current options: links when LinkTo
// is set, otherwise buttons driven by the browser behaviour.
func (pagination *RootComponent) arrange() {
	node := pagination.element.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	pagination.element.RemoveAttribute("x-data")
	pagination.element.RemoveAttribute("x-modelable")

	list := element.Ul().Element()
	recipe.Part(list, partList)
	pagination.element.Children(list)

	page, total := pagination.currentPage(), pagination.totalPages()
	if pagination.linkTo == nil {
		paginationData.Attach(pagination.element, paginationOptions{
			Page: page, TotalPages: total, SiblingCount: pagination.siblingCount, BoundaryCount: pagination.boundaryCount,
		})
		behavior.Controllable(pagination.element, "page")
		pageNumberMessage.Attach(pagination.element, messages.Messages.Templates().PageNumber())
		pageOfMessage.Attach(pagination.element, messages.Messages.Templates().PageOf())
	}

	list.Children(element.Li(pagination.trigger(partPrevTrigger, page-1, page <= 1, ui.GlyphChevronLeft, messages.Messages.PreviousPage(), previousBinding)))
	if pagination.compact {
		list.Children(element.Li(pagination.pageText(page, total)))
	} else {
		for slot, entry := range pageRange(page, total, pagination.siblingCount, pagination.boundaryCount) {
			list.Children(pagination.slot(slot, entry, page))
		}
	}
	list.Children(element.Li(pagination.trigger(partNextTrigger, page+1, page >= total, ui.GlyphChevronRight, messages.Messages.NextPage(), nextBinding)))
}

// trigger renders the previous or next control, which goes to target and
// is disabled at the end of the pages.
func (pagination *RootComponent) trigger(part string, target int, disabled bool, theGlyph ui.GlyphName, label i18n.Phrase, binding behavior.ScriptBinding) *element.HtmlElement {
	element := pagination.control(target, disabled)
	recipe.Part(element, part)
	element.AriaTranslation("label", label)
	element.Children(glyph.Render(theGlyph))
	if pagination.linkTo == nil {
		binding.Bind(element)
	}
	return element
}

// slot renders one entry of the page range: a page, or an ellipsis. In a
// pagination without links each slot holds both, showing the one its
// entry needs, so the browser behaviour can turn one into the other.
func (pagination *RootComponent) slot(slot int, entry int, page int) *element.HtmlElement {
	item := element.Li().Element()
	if pagination.linkTo != nil {
		if entry == ellipsis {
			return item.Children(newEllipsis())
		}
		return item.Children(pagination.pageItem(entry, page))
	}

	button, dots := pagination.pageItem(entry, page), newEllipsis()
	for _, element := range []*element.HtmlElement{button, dots} {
		element.AddAttribute("data-slot", strconv.Itoa(slot))
	}
	pageBinding.Bind(button)
	ellipsisBinding.Bind(dots)
	if entry == ellipsis {
		button.AddAttributeBool("hidden")
	} else {
		dots.AddAttributeBool("hidden")
	}
	return item.Children(button, dots)
}

// pageItem renders the control of page entry, marked when it is the
// current page.
func (pagination *RootComponent) pageItem(entry int, page int) *element.HtmlElement {
	theElement := pagination.control(entry, false)
	recipe.Part(theElement, partItem)
	if entry == ellipsis {
		return theElement
	}
	theElement.AriaTranslation("label", messages.Messages.PageNumber(entry))
	theElement.Children(element.Text(strconv.Itoa(entry)))
	if entry == page {
		theElement.Aria("current", "page")
	}
	return theElement
}

// control renders a link to page, or a button when there are no links. A
// disabled link has no address, so it is neither followed nor focused.
func (pagination *RootComponent) control(page int, disabled bool) *element.HtmlElement {
	if pagination.linkTo == nil {
		element := element.Button().Element()
		element.AddAttribute("type", "button")
		if disabled {
			element.AddAttributeBool("disabled")
		}
		return element
	}
	element := element.A().Element()
	if disabled {
		element.Role("link")
		element.Aria("disabled", "true")
	} else {
		element.AddAttribute("href", pagination.linkTo(page))
	}
	return element
}

// pageText renders "Page 3 of 12".
func (pagination *RootComponent) pageText(page int, total int) *element.HtmlElement {
	element := element.Span(element.Translation(messages.Messages.PageOf(page, total))).Element()
	recipe.Part(element, partPageText)
	element.Aria("live", "polite")
	if pagination.linkTo == nil {
		pageTextBinding.Bind(element)
	}
	return element
}

// newEllipsis renders the mark standing for left-out pages, hidden from
// assistive technology.
func newEllipsis() *element.HtmlElement {
	element := element.Span(glyph.Render(ui.GlyphMore)).Element()
	recipe.Part(element, partEllipsis)
	element.Aria("hidden", "true")
	return element
}
