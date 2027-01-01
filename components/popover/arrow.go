package popover

import "github.com/raitucarp/gomix/element"

// ArrowComponent is the small pointer from the panel to the trigger.
type ArrowComponent struct {
	element *element.HtmlElement
}

// Arrow renders a pointer from the panel to the trigger, on whichever
// side the panel is placed. Put it first in the content.
func Arrow() *ArrowComponent {
	tag := element.Div().Element()
	recipe.Part(tag, partArrow)
	tag.AriaHidden(true)
	return &ArrowComponent{element: tag}
}

// Element returns the arrow's element.
func (arrow *ArrowComponent) Element() *element.HtmlElement { return arrow.element }
