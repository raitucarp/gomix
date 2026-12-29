package hover_card

// ArrowComponent is the small pointer from the card to the link.
type ArrowComponent struct {
	element *HtmlElement
}

// Arrow renders a pointer from the card to the link, on whichever side
// the card is placed. Put it first in the content.
func Arrow() *ArrowComponent {
	return &ArrowComponent{element: PopoverArrow().Element()}
}

// Element returns the arrow's element.
func (arrow *ArrowComponent) Element() *HtmlElement { return arrow.element }
