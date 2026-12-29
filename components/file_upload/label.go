package file_upload

// LabelComponent names the file field.
type LabelComponent struct {
	element *HtmlElement
}

// Label renders the field's visible name, e.g. "Attachments".
func Label(text string) *LabelComponent {
	element := labelElement()
	element.Children(Text(text))
	recipe.Part(element, partLabel)
	return &LabelComponent{element: element}
}

// Element returns the label's element.
func (label *LabelComponent) Element() *HtmlElement { return label.element }

// labelElement renders a label element. This package names its own part
// Label, which hides the element constructor of that name.
func labelElement() *HtmlElement {
	element := Span().Element()
	element.ChangeTagName("label")
	return element
}
