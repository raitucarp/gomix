package popover

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TitleComponent is the popover's heading, which names it.
type TitleComponent struct {
	element *element.HtmlElement
}

// Title renders the popover's heading. The popover is labelled by it.
func Title(children ...components.IsComponent) *TitleComponent {
	element := element.H2().Element()
	recipe.Part(element, partTitle)
	appendChildren(element, children)
	return &TitleComponent{element: element}
}

// Element returns the title's element.
func (title *TitleComponent) Element() *element.HtmlElement { return title.element }

// Component returns the title for utility styles.
func (title *TitleComponent) Component() *components.Comp { return &components.Comp{El: title.element} }
