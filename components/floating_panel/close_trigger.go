package floating_panel

// CloseTriggerComponent is the button that closes the panel.
type CloseTriggerComponent struct {
	element *HtmlElement
}

// CloseTrigger renders a button with a close glyph that closes the panel.
func CloseTrigger() *CloseTriggerComponent {
	element := Button(GlyphRender(GlyphClose)).Type(ButtonTypeButton).Element()
	recipe.Part(element, partCloseTrigger)
	element.AriaTranslation("label", Messages.Close())
	return &CloseTriggerComponent{element: element}
}

// Label sets what the button is called for assistive technology. It is
// "Close" unless set.
func (trigger *CloseTriggerComponent) Label(label string) *CloseTriggerComponent {
	trigger.element.Aria("label", label)
	return trigger
}

// Element returns the button's element.
func (trigger *CloseTriggerComponent) Element() *HtmlElement { return trigger.element }
