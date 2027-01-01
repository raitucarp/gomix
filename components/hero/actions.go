package hero

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ActionsComponent holds a hero's buttons.
type ActionsComponent struct {
	element *element.HtmlElement
}

// Actions renders a row of buttons or links: what a visitor can do next,
// the main one first.
func Actions(children ...components.IsComponent) *ActionsComponent {
	return &ActionsComponent{element: part(element.Div().Element(), partActions, children)}
}

// Element returns the actions' element.
func (actions *ActionsComponent) Element() *element.HtmlElement { return actions.element }
