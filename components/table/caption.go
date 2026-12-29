package table

// CaptionComponent is a table's title.
type CaptionComponent struct {
	element *HtmlElement
}

// Caption renders a table's title, shown under it unless Top is set.
func Caption(children ...IsComponent) *CaptionComponent {
	element := Div().Element()
	element.ChangeTagName("caption")
	recipe.Part(element, partCaption)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &CaptionComponent{element: element}
}

// Top shows the caption above the table.
func (caption *CaptionComponent) Top() *CaptionComponent {
	caption.element.AddAttribute("data-placement", "top")
	caption.element.Style(CaptionTop(), Mt(0), Mb(3))
	return caption
}

// Element returns the caption's element.
func (caption *CaptionComponent) Element() *HtmlElement { return caption.element }
