package accordion

// TriggerComponent is the heading that opens and closes an item.
type TriggerComponent struct {
	element *HtmlElement
}

// Trigger renders an item's heading, followed by its indicator.
func Trigger(children ...IsComponent) *TriggerComponent {
	element := Summary().Element()
	recipe.Part(element, partTrigger)
	RovingItem(element)
	for _, child := range children {
		element.Children(child.Element())
	}
	indicator := GlyphRender(GlyphChevronDown)
	recipe.Part(indicator, partIndicator)
	element.Children(indicator)
	return &TriggerComponent{element: element}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *HtmlElement { return trigger.element }
