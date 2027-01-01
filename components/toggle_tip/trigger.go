package toggle_tip

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// TriggerComponent is the button that shows and hides the tip.
type TriggerComponent struct {
	element *element.HtmlElement
}

// Trigger renders the button that toggles the tip. With no children it
// shows an info glyph and is named "More information".
func Trigger(children ...components.IsComponent) *TriggerComponent {
	tag := element.Button().Type(element.ButtonTypeButton).Element()
	recipe.Part(tag, partTrigger)
	if len(children) == 0 {
		tag.Children(glyph.Render(ui.GlyphInfo))
		tag.AriaLabelTranslation(messages.Messages.MoreInformation())
	}
	for _, child := range children {
		tag.Children(child.Element())
	}
	return &TriggerComponent{element: tag}
}

// Label sets the button's accessible name, needed when it shows only a
// glyph.
func (trigger *TriggerComponent) Label(label string) *TriggerComponent {
	trigger.element.AriaLabel(label)
	return trigger
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *element.HtmlElement { return trigger.element }

// Component returns the trigger for utility styles.
func (trigger *TriggerComponent) Component() *components.Comp {
	return &components.Comp{El: trigger.element}
}
