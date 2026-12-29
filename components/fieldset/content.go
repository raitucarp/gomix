package fieldset

// ContentComponent holds the fieldset's fields.
type ContentComponent struct {
	element *HtmlElement
}

// Content renders the fieldset's controls or fields, spaced as a stack.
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
