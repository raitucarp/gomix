package skipnav

// ContentComponent is the place the skip link moves focus to.
type ContentComponent struct {
	element *HtmlElement
}

// Content renders the target of the skip link around children, usually
// the page's main element. It takes focus from the link without joining
// the tab order.
func Content(children ...IsComponent) *ContentComponent {
	element := Div().Element()
	recipe.Part(element, partContent)
	element.AddAttribute("id", DefaultTarget)
	element.AddAttribute("tabindex", "-1")
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Id names the content, for a link whose Target is not the default.
func (content *ContentComponent) Id(id string) *ContentComponent {
	content.element.AddAttribute("id", id)
	return content
}

// Element returns the content's element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }
