package popover

// CloseTriggerComponent is the close button in the popover's corner.
type CloseTriggerComponent struct {
	element *HtmlElement
}

// CloseTrigger renders a button with a close glyph that closes the
// popover. Put it in the content.
func CloseTrigger() *CloseTriggerComponent {
	element := Button(GlyphRender(GlyphClose)).Type(ButtonTypeButton).Element()
	recipe.Part(element, partCloseTrigger)
	element.AriaTranslation("label", Messages.Close())
	return &CloseTriggerComponent{element: element}
}

// Label sets the button's accessible name, "Close" by default.
func (closeTrigger *CloseTriggerComponent) Label(label string) *CloseTriggerComponent {
	closeTrigger.element.Aria("label", label)
	return closeTrigger
}

// Element returns the close trigger's element.
func (closeTrigger *CloseTriggerComponent) Element() *HtmlElement { return closeTrigger.element }
