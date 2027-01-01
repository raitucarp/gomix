package menu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// TriggerComponent is the menu button: it opens the menu, which is placed
// next to it.
type TriggerComponent struct {
	element *element.HtmlElement
}

// Trigger renders the menu button. Enter, Space and the down arrow open
// the menu on its first item, the up arrow on its last.
func Trigger(children ...components.IsComponent) *TriggerComponent {
	element := element.Button().Type(element.ButtonTypeButton).Element()
	recipe.Part(element, partTrigger)
	appendChildren(element, children)
	element.Aria("haspopup", "menu")
	element.Aria("expanded", "false")
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *element.HtmlElement { return trigger.element }

// Component returns the trigger for utility styles.
func (trigger *TriggerComponent) Component() *components.Comp {
	return &components.Comp{El: trigger.element}
}
