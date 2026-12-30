package blockquote

// CaptionComponent is the attribution of a quotation.
type CaptionComponent struct {
	element *HtmlElement
}

// Caption renders the attribution in a figcaption element. Wrap the name
// of the work, or of who said it, in a Cite.
func Caption(children ...IsComponent) *CaptionComponent {
	element := Span().Element()
	element.ChangeTagName("figcaption")
	recipe.Part(element, partCaption)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &CaptionComponent{element: element}
}

// Element returns the figcaption element.
func (caption *CaptionComponent) Element() *HtmlElement { return caption.element }
