package command

// ModalTriggerComponent is a button that opens a palette's dialog.
type ModalTriggerComponent struct {
	element *HtmlElement
}

// ModalTrigger renders a button that opens modal, through the platform's
// invoker commands where supported and the dialog's behaviour elsewhere.
func ModalTrigger(modal *ModalComponent, children ...IsComponent) *ModalTriggerComponent {
	element := Button().Type(ButtonTypeButton).Element()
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
func (trigger *ModalTriggerComponent) Element() *HtmlElement { return trigger.element }
