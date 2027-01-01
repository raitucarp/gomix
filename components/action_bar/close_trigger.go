package action_bar

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// CloseTriggerComponent is the button that clears the selection.
type CloseTriggerComponent struct {
	element *element.HtmlElement
}

// CloseTrigger renders a button with a close glyph that unchecks the
// selected items and hides the bar.
func CloseTrigger() *CloseTriggerComponent {
	element := element.Button(glyph.Render(ui.GlyphClose)).Type(element.ButtonTypeButton).Element()
	recipe.Part(element, partCloseTrigger)
	element.AriaTranslation("label", messages.Messages.ClearSelection())
	return &CloseTriggerComponent{element: element}
}

// Label sets what the button is called for assistive technology. It is
// "Clear selection" unless set.
func (trigger *CloseTriggerComponent) Label(label string) *CloseTriggerComponent {
	trigger.element.Aria("label", label)
	return trigger
}

// Element returns the button's element.
func (trigger *CloseTriggerComponent) Element() *element.HtmlElement { return trigger.element }
