package steps

// PrevTriggerComponent is the button that goes back a step.
type PrevTriggerComponent struct {
	element *HtmlElement
}

// PrevTrigger renders the button that goes back a step; it is disabled on
// the first step.
func PrevTrigger(children ...IsComponent) *PrevTriggerComponent {
	element := Button().Element()
	recipe.Part(element, partPrevTrigger)
	element.AddAttribute("type", "button")
	AttachBinding(element, previousBinding)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &PrevTriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *PrevTriggerComponent) Element() *HtmlElement { return trigger.element }
