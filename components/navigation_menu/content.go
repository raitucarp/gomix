package navigationmenu

// ContentComponent is an entry's panel of further links.
type ContentComponent struct {
	element *HtmlElement
}

// Content renders a panel. It is a popover, so it shows above the page and
// closes on Escape or a click elsewhere; the arrow keys, Home and End move
// between its links.
func Content(children ...IsComponent) *ContentComponent {
	element := Div().Element()
	recipe.Part(element, partContent)
	element.AddAttribute("popover", "auto")
	element.AddAttribute("data-state", "closed")
	AttachBinding(element, contentBinding)

	// The links are a focus group of their own, on an element of their own,
	// since the panel already takes the content binding.
	links := Div().Element()
	recipe.Part(links, partLinkGroup)
	RovingFocus(links, RovingOptions{NoTypeahead: true})
	for _, child := range children {
		links.Children(child.Element())
	}
	element.Children(links)
	return &ContentComponent{element: element}
}

// Element returns the panel's element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }
