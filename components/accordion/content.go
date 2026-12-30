package accordion

// ContentComponent is the section an item shows when open.
type ContentComponent struct {
	element *HtmlElement
}

// Content renders an item's section.
func Content(children ...IsComponent) *ContentComponent {
	element := Div().Element()
	recipe.Part(element, partContent)
	element.AddAttribute("role", "region")
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Element returns the content's element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }
