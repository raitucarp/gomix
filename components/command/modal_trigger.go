package command

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ModalTriggerComponent is a button that opens a palette's dialog.
type ModalTriggerComponent struct {
	element *element.HtmlElement
}

// ModalTrigger renders a button that opens modal, through the platform's
// invoker commands where supported and the dialog's behaviour elsewhere.
func ModalTrigger(modal *ModalComponent, children ...components.IsComponent) *ModalTriggerComponent {
	element := element.Button().Type(element.ButtonTypeButton).Element()
	recipe.Part(element, partModalTrigger)
	element.AddAttribute("commandfor", modal.element.GetAttribute("id"))
	element.AddAttribute("command", "show-modal")
	element.Aria("haspopup", "dialog")
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ModalTriggerComponent{element: element}
}

// Element returns the button's element.
func (trigger *ModalTriggerComponent) Element() *element.HtmlElement { return trigger.element }
