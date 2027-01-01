package dialog

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ActionTriggerComponent is a button in the footer that closes the
// dialog, such as Cancel or Confirm.
type ActionTriggerComponent struct {
	element *element.HtmlElement
}

// ActionTrigger renders a button that closes the dialog.
func ActionTrigger(children ...components.IsComponent) *ActionTriggerComponent {
	element := element.Button().Type(element.ButtonTypeButton).Element()
	recipe.Part(element, partActionTrigger)
	appendChildren(element, children)
	element.AddAttribute("data-variant", string(VariantOutline))
	return &ActionTriggerComponent{element: element}
}

// Variant sets the button's look.
func (action *ActionTriggerComponent) Variant(variant ActionVariant) *ActionTriggerComponent {
	action.element.AddAttribute("data-variant", string(variant))
	return action
}

// Value sets the dialog element's returnValue when this button closes
// it, so a script or a form can tell which action was chosen.
func (action *ActionTriggerComponent) Value(value string) *ActionTriggerComponent {
	action.element.AddAttribute("value", value)
	return action
}

// Element returns the action trigger's element.
func (action *ActionTriggerComponent) Element() *element.HtmlElement { return action.element }

// Component returns the action trigger for utility styles.
func (action *ActionTriggerComponent) Component() *components.Comp {
	return &components.Comp{El: action.element}
}
