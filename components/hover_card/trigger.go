package hover_card

// TriggerComponent is the link the card previews.
type TriggerComponent struct {
	element *HtmlElement
}

// Trigger renders a link to address. Resting the pointer on it, or
// focusing it, shows the card.
func Trigger(address string, children ...IsComponent) *TriggerComponent {
	element := A().Href(address).Element()
	recipe.Part(element, partTrigger)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }

// Component returns the trigger for utility styles.
func (trigger *TriggerComponent) Component() *Comp { return &Comp{El: trigger.element} }
