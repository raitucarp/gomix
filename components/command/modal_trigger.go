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
	tag := element.Button().Type(element.ButtonTypeButton).Element()
	recipe.Part(tag, partModalTrigger)
	tag.AddAttribute("commandfor", modal.element.GetAttribute("id"))
	tag.AddAttribute("command", "show-modal")
	tag.AriaHasPopupDialog()
	for _, child := range children {
		tag.Children(child.Element())
	}
	return &ModalTriggerComponent{element: tag}
}

// Element returns the button's element.
func (trigger *ModalTriggerComponent) Element() *element.HtmlElement { return trigger.element }
