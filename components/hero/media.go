package hero

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// MediaComponent is a hero's picture or demo.
type MediaComponent struct {
	element *element.HtmlElement
}

// Media renders a picture, a video or a demo of the product: beside the
// text in LayoutSplit, under it in LayoutCentered. Give a picture a text
// alternative, or mark it decorative.
func Media(children ...components.IsComponent) *MediaComponent {
	return &MediaComponent{element: part(element.Div().Element(), partMedia, children)}
}

// Element returns the media's element.
func (media *MediaComponent) Element() *element.HtmlElement { return media.element }
