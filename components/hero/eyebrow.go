package hero

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// EyebrowComponent is the short line above a hero's title.
type EyebrowComponent struct {
	element *element.HtmlElement
}

// Eyebrow renders a short line above the title, such as the product's
// category or a piece of news, in the palette's colour.
func Eyebrow(children ...components.IsComponent) *EyebrowComponent {
	return &EyebrowComponent{element: part(element.P().Element(), partEyebrow, children)}
}

// Element returns the eyebrow's element.
func (eyebrow *EyebrowComponent) Element() *element.HtmlElement { return eyebrow.element }
