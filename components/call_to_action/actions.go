package call_to_action

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ActionsComponent holds a call to action's buttons.
type ActionsComponent struct {
	element *element.HtmlElement
}

// Actions renders the band's buttons or links, the main one first.
func Actions(children ...components.IsComponent) *ActionsComponent {
	return &ActionsComponent{element: part(element.Div().Element(), partActions, children)}
}

// Element returns the actions' element.
func (actions *ActionsComponent) Element() *element.HtmlElement { return actions.element }
