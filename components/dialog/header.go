package dialog

// HeaderComponent holds the title and description at the top of the dialog.
type HeaderComponent struct {
	element *HtmlElement
}

// Header renders the title and description at the top of the dialog.
func Header(children ...IsComponent) *HeaderComponent {
	element := Div().Element()
	recipe.Part(element, partHeader)
	appendChildren(element, children)
	return &HeaderComponent{element: element}
}

// Element returns the header's element.
func (header *HeaderComponent) Element() *HtmlElement { return header.element }

// Component returns the header for utility styles.
func (header *HeaderComponent) Component() *Comp { return &Comp{El: header.element} }
