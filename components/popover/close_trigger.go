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
	element := element.Button(glyph.Render(ui.GlyphClose)).Type(element.ButtonTypeButton).Element()
	recipe.Part(element, partCloseTrigger)
	element.AriaTranslation("label", messages.Messages.Close())
	return &CloseTriggerComponent{element: element}
}

// Label sets the button's accessible name, "Close" by default.
func (closeTrigger *CloseTriggerComponent) Label(label string) *CloseTriggerComponent {
	closeTrigger.element.Aria("label", label)
	return closeTrigger
}

// Element returns the close trigger's element.
func (closeTrigger *CloseTriggerComponent) Element() *element.HtmlElement {
	return closeTrigger.element
}
