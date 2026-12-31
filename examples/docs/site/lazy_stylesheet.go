package site

// lazyStylesheetAttribute holds, on an element, the address of the
// stylesheet the lazy stylesheet script links once the element comes near
// the viewport.
const lazyStylesheetAttribute = "data-lazy-stylesheet"

// LazyStylesheet has the stylesheet at address linked only once element
// comes near the viewport, so a page that shows many fonts downloads only
// those the reader scrolls to. A page links each address once, however
// many elements name it.
func LazyStylesheet(element *HtmlElement, address string) *HtmlElement {
	element.AddAttribute(lazyStylesheetAttribute, address)
	return element
}
