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
	triggerBinding.Bind(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	indicator := GlyphRender(GlyphChevronDown)
	recipe.Part(indicator, partTriggerIndicator)
	element.Children(indicator)
	return &TriggerComponent{element: element}
}

// Current marks the entry as holding the page the reader is on, as when one
// of its panel's links is current, so the bar shows where the reader is
// while the panel is shut.
func (trigger *TriggerComponent) Current() *TriggerComponent {
	trigger.element.Aria("current", "true")
	return trigger
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }
