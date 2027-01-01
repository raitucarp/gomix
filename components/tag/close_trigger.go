package tag

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// CloseTriggerComponent is the button that removes a tag.
type CloseTriggerComponent struct {
	element *element.HtmlElement
}

// CloseTrigger renders the button that removes its tag. Pressing it
// dispatches a cancelable "tag-close" event from the tag; unless a listener
// cancels it, the tag hides itself and focus moves to the next tag's close
// trigger, or the previous one's for the last tag.
func CloseTrigger() *CloseTriggerComponent {
	element := element.Button().Type(element.ButtonTypeButton).Element()
	recipe.Part(element, partCloseTrigger)
	element.AriaTranslation("label", messages.Messages.Remove())
	element.Children(glyph.Render(glyph.Close))
	return &CloseTriggerComponent{element: element}
}

// Label names the button for assistive technology, such as "Remove
// design"; it is "Remove" by default.
func (trigger *CloseTriggerComponent) Label(text string) *CloseTriggerComponent {
	trigger.element.Aria("label", text)
	return trigger
}

// Disabled keeps the button from removing its tag.
func (trigger *CloseTriggerComponent) Disabled() *CloseTriggerComponent {
	trigger.element.AddAttributeBool("disabled")
	return trigger
}

// Element returns the close trigger's element.
func (trigger *CloseTriggerComponent) Element() *element.HtmlElement { return trigger.element }
