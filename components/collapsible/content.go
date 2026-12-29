package collapsible

// ContentComponent is the section the collapsible shows when open.
type ContentComponent struct {
	element *HtmlElement
}

// Content renders the collapsible's section. Padding belongs on this part,
// not on the details-content box that slides, so the slide stays smooth.
func Content(children ...IsComponent) *ContentComponent {
	element := Div().Element()
	recipe.Part(element, partContent)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Element returns the content's element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }
