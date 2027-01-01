package popover

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// CloseTriggerComponent is the close button in the popover's corner.
type CloseTriggerComponent struct {
	element *element.HtmlElement
}

// CloseTrigger renders a button with a close glyph that closes the
// popover. Put it in the content.
func CloseTrigger() *CloseTriggerComponent {
	tag := element.Button(glyph.Render(ui.GlyphClose)).Type(element.ButtonTypeButton).Element()
	recipe.Part(tag, partCloseTrigger)
	tag.AriaLabelTranslation(messages.Messages.Close())
	return &CloseTriggerComponent{element: tag}
}

// Label sets the button's accessible name, "Close" by default.
func (closeTrigger *CloseTriggerComponent) Label(label string) *CloseTriggerComponent {
	closeTrigger.element.AriaLabel(label)
	return closeTrigger
}

// Element returns the close trigger's element.
func (closeTrigger *CloseTriggerComponent) Element() *element.HtmlElement {
	return closeTrigger.element
}
