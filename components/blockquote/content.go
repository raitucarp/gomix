package blockquote

// ContentComponent is the quoted words.
type ContentComponent struct {
	element *HtmlElement
}

// Content renders the quoted words in a blockquote element.
func Content(children ...IsComponent) *ContentComponent {
	element := Blockquote().Element()
	recipe.Part(element, partContent)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ContentComponent{element: element}
}

// Cite records the address of the quotation's source.
func (content *ContentComponent) Cite(address string) *ContentComponent {
	content.element.AddAttribute("cite", address)
	return content
}

// Element returns the blockquote element.
func (content *ContentComponent) Element() *HtmlElement { return content.element }
