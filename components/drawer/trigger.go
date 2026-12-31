package drawer

// TriggerComponent is a button that opens the drawer.
type TriggerComponent struct {
	element *HtmlElement
}

// Trigger renders a button that opens the drawer it is placed in. A
// drawer may have several.
func Trigger(children ...IsComponent) *TriggerComponent {
	element := Button().Type(ButtonTypeButton).Element()
	recipe.Part(element, partTrigger)
	appendChildren(element, children)
	return &TriggerComponent{element: element}
}

// Opens makes the trigger open drawer from outside it, such as a menu
// button in a site's bar for a drawer docked beside the page. Call it
// after Dock, as a docked drawer opens another way; the trigger hides
// where the drawer docks.
func (trigger *TriggerComponent) Opens(drawer *RootComponent) *TriggerComponent {
	open, _ := drawer.commands()
	Invoke(trigger.element, drawer.identifier, open)
	trigger.element.AddAttribute("aria-controls", drawer.identifier)
	if drawer.dock != "" {
		recipe.Set(trigger.element, keyDock, string(drawer.dock))
	} else {
		trigger.element.AddAttribute("aria-haspopup", "drawer")
	}
	return trigger
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }

// Component returns the trigger for utility styles.
func (trigger *TriggerComponent) Component() *Comp { return &Comp{El: trigger.element} }

// appendChildren adds the elements of components to element.
func appendChildren(element *HtmlElement, components []IsComponent) {
	for _, component := range components {
		element.Children(component.Element())
	}
}
