package collapsible

// TriggerComponent is the heading that opens and closes the collapsible.
type TriggerComponent struct {
	element *HtmlElement
}

// Trigger renders the collapsible's heading. Add an Indicator among the
// children to show a chevron that turns when the collapsible opens.
func Trigger(children ...IsComponent) *TriggerComponent {
	element := Summary().Element()
	recipe.Part(element, partTrigger)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }
