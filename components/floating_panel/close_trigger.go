package floating_panel

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// CloseTriggerComponent is the button that closes the panel.
type CloseTriggerComponent struct {
	element *element.HtmlElement
}

// CloseTrigger renders a button with a close glyph that closes the panel.
func CloseTrigger() *CloseTriggerComponent {
	tag := element.Button(glyph.Render(ui.GlyphClose)).Type(element.ButtonTypeButton).Element()
	recipe.Part(tag, partCloseTrigger)
	tag.AriaLabelTranslation(messages.Messages.Close())
	return &CloseTriggerComponent{element: tag}
}

// Label sets what the button is called for assistive technology. It is
// "Close" unless set.
func (trigger *CloseTriggerComponent) Label(label string) *CloseTriggerComponent {
	trigger.element.AriaLabel(label)
	return trigger
}

// Element returns the button's element.
func (trigger *CloseTriggerComponent) Element() *element.HtmlElement { return trigger.element }
