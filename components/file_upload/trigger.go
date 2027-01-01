package file_upload

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// TriggerComponent is a button-like label that opens the file picker.
type TriggerComponent struct {
	element *element.HtmlElement
}

// Trigger renders a button that opens the file picker. Without children it
// shows an upload icon and "Choose files".
func Trigger(children ...components.IsComponent) *TriggerComponent {
	theElement := labelElement()
	recipe.Part(theElement, partTrigger)
	if len(children) == 0 {
		theElement.Children(glyph.Render(ui.GlyphUpload), element.Translation(messages.Messages.ChooseFiles()))
	}
	for _, child := range children {
		theElement.Children(child.Element())
	}
	return &TriggerComponent{element: theElement}
}

// Element returns the trigger's element.
func (trigger *TriggerComponent) Element() *element.HtmlElement { return trigger.element }

// ClearTriggerComponent is a button that removes every chosen file.
type ClearTriggerComponent struct {
	element *element.HtmlElement
}

// ClearTrigger renders a button, shown once files are chosen, that removes
// them all. Without children it reads "Remove all".
func ClearTrigger(children ...components.IsComponent) *ClearTriggerComponent {
	theElement := element.Button().Type(element.ButtonTypeButton).Element()
	recipe.Part(theElement, partClearTrigger)
	if len(children) == 0 {
		theElement.Children(element.Translation(messages.Messages.RemoveAll()))
	}
	for _, child := range children {
		theElement.Children(child.Element())
	}
	theElement.AddAttributeBool("hidden") // shown once files are chosen
	clearTriggerBinding.Bind(theElement)
	return &ClearTriggerComponent{element: theElement}
}

// Element returns the clear trigger's element.
func (trigger *ClearTriggerComponent) Element() *element.HtmlElement { return trigger.element }
