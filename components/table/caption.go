package table

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// CaptionComponent is a table's title.
type CaptionComponent struct {
	element *element.HtmlElement
}

// Caption renders a table's title, shown under it unless Top is set.
func Caption(children ...components.IsComponent) *CaptionComponent {
	element := element.Div().Element()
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
	caption.element.Style(styles.CaptionTop(), styles.Mt(0), styles.Mb(3))
	return caption
}

// Element returns the caption's element.
func (caption *CaptionComponent) Element() *element.HtmlElement { return caption.element }
