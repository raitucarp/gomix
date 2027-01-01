package empty_state

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ActionsComponent holds an empty state's buttons.
type ActionsComponent struct {
	element *element.HtmlElement
}

// Actions renders a row of buttons or links that fill the empty space.
func Actions(children ...components.IsComponent) *ActionsComponent {
	element := element.Div().Element()
	recipe.Part(element, partActions)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ActionsComponent{element: element}
}

// Element returns the actions' element.
func (actions *ActionsComponent) Element() *element.HtmlElement { return actions.element }
