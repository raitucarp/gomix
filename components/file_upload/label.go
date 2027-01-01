package file_upload

import "github.com/raitucarp/gomix/element"

// LabelComponent names the file field.
type LabelComponent struct {
	element *element.HtmlElement
}

// Label renders the field's visible name, e.g. "Attachments".
func Label(text string) *LabelComponent {
	theElement := labelElement()
	theElement.Children(element.Text(text))
	recipe.Part(theElement, partLabel)
	return &LabelComponent{element: theElement}
}

// Element returns the label's element.
func (label *LabelComponent) Element() *element.HtmlElement { return label.element }

// labelElement renders a label element. This package names its own part
// Label, which hides the element constructor of that name.
func labelElement() *element.HtmlElement {
	element := element.Span().Element()
	element.ChangeTagName("label")
	return element
}
