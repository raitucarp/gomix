package hover_card

import (
	"github.com/raitucarp/gomix/components/popover"
	"github.com/raitucarp/gomix/element"
)

// ArrowComponent is the small pointer from the card to the link.
type ArrowComponent struct {
	element *element.HtmlElement
}

// Arrow renders a pointer from the card to the link, on whichever side
// the card is placed. Put it first in the content. It is a span, like
// the card, so the card can sit in a paragraph.
func Arrow() *ArrowComponent {
	return &ArrowComponent{element: popover.Arrow().Element().As(element.Span())}
}

// Element returns the arrow's element.
func (arrow *ArrowComponent) Element() *element.HtmlElement { return arrow.element }
