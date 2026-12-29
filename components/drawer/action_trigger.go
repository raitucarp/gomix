package drawer

// ActionTriggerComponent is a button in the footer that closes the
// drawer, such as Cancel or Confirm.
type ActionTriggerComponent struct {
	element *HtmlElement
}

// ActionTrigger renders a button that closes the drawer.
func ActionTrigger(children ...IsComponent) *ActionTriggerComponent {
	element := Button().Type(ButtonTypeButton).Element()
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

// Value sets the drawer element's returnValue when this button closes
// it, so a script or a form can tell which action was chosen.
func (action *ActionTriggerComponent) Value(value string) *ActionTriggerComponent {
	action.element.AddAttribute("value", value)
	return action
}

// Element returns the action trigger's element.
func (action *ActionTriggerComponent) Element() *HtmlElement { return action.element }

// Component returns the action trigger for utility styles.
func (action *ActionTriggerComponent) Component() *Comp { return &Comp{El: action.element} }
