package accordion

// ItemComponent is one heading and the section it shows or hides.
type ItemComponent struct {
	value   string
	element *HtmlElement
	trigger *TriggerComponent
	content *ContentComponent
}

// Item renders an item. Its value names it for DefaultValue.
func Item(value string, trigger *TriggerComponent, content *ContentComponent) *ItemComponent {
	element := Details(trigger.element, content.element).Element()
	recipe.Part(element, partItem)
	element.AddAttribute("data-value", value)
	return &ItemComponent{value: value, element: element, trigger: trigger, content: content}
}

// Disabled keeps the item from being opened or closed: its heading is
// dimmed, ignores the pointer, and leaves the focus order, as a disabled
// control does.
func (item *ItemComponent) Disabled() *ItemComponent {
	item.element.AddAttributeBool("data-disabled")
	heading := item.trigger.element
	heading.Aria("disabled", "true")
	heading.AddAttribute("tabindex", "-1") // the focus group skips it too
	return item
}

// Element returns the item's element.
func (item *ItemComponent) Element() *HtmlElement { return item.element }
