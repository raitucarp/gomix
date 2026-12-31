package action_bar

// CloseTriggerComponent is the button that clears the selection.
type CloseTriggerComponent struct {
	element *HtmlElement
}

// CloseTrigger renders a button with a close glyph that unchecks the
// selected items and hides the bar.
func CloseTrigger() *CloseTriggerComponent {
	element := Button(GlyphRender(GlyphClose)).Type(ButtonTypeButton).Element()
	recipe.Part(element, partCloseTrigger)
	element.AriaTranslation("label", Messages.ClearSelection())
	return &CloseTriggerComponent{element: element}
}

// Label sets what the button is called for assistive technology. It is
// "Clear selection" unless set.
func (trigger *CloseTriggerComponent) Label(label string) *CloseTriggerComponent {
	trigger.element.Aria("label", label)
	return trigger
}

// Element returns the button's element.
func (trigger *CloseTriggerComponent) Element() *HtmlElement { return trigger.element }
