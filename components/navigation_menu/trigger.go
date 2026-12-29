package navigationmenu

// TriggerComponent is the button that opens an entry's panel.
type TriggerComponent struct {
	element *HtmlElement
}

// Trigger renders an entry's button, followed by a chevron that turns
// while its panel is open.
func Trigger(children ...IsComponent) *TriggerComponent {
	element := Button().Element()
	recipe.Part(element, partTrigger)
	element.AddAttribute("type", "button")
	element.Aria("expanded", "false")
	element.AddAttribute("data-state", "closed")
	RovingItem(element)
	AttachBinding(element, triggerBinding)
	for _, child := range children {
		element.Children(child.Element())
	}
	indicator := GlyphRender(GlyphChevronDown)
	recipe.Part(indicator, partTriggerIndicator)
	element.Children(indicator)
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }
