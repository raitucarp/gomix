package tour

// TriggerComponent is a button that starts a tour.
type TriggerComponent struct {
	element *HtmlElement
}

// Trigger renders a button that starts tour, from its first step. It may
// sit anywhere on the page: it sends the tour a command (commandfor and
// command), which the tour's behaviour also listens for in browsers
// without invoker commands.
func Trigger(tour *RootComponent, children ...IsComponent) *TriggerComponent {
	element := Button().Element()
	recipe.Part(element, partTrigger)
	element.AddAttribute("type", "button")
	element.AddAttribute("commandfor", tour.element.GetAttribute("id"))
	element.AddAttribute("command", startCommand)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }
