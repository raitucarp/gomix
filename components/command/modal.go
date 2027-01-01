package command

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// ModalComponent is a dialog element holding a command palette.
type ModalComponent struct {
	element *element.HtmlElement
	options dialogOptions
}

// Modal puts a command palette in a modal dialog element, closed until a
// ModalTrigger or its Hotkey opens it. Clicking outside it or pressing
// Escape closes it, and running a command closes it too; closing empties
// the palette's input.
func Modal(palette *RootComponent) *ModalComponent {
	recipe.Set(palette.element, ui.KeyVariant, string(Plain))
	palette.input.AddAttributeBool("autofocus")
	dialog := element.Dialog(palette.element).Element()
	recipe.Part(dialog, partModal)
	dialog.Id(element.ElementIdentifier(palette.identifier))
	dialog.AddAttribute("closedby", "any")
	dialog.AriaTranslation("label", messages.Messages.CommandPalette())
	dialogBinding.Bind(dialog)
	modal := &ModalComponent{element: dialog}
	modal.update()
	return modal
}

// update gives the dialog its behaviour with the current options.
func (modal *ModalComponent) update() {
	dialogData.Attach(modal.element, modal.options)
}

// Hotkey opens and closes the dialog when the user presses Control, or
// Command on Apple keyboards, with key, such as Hotkey("k").
func (modal *ModalComponent) Hotkey(key string) *ModalComponent {
	modal.options.Hotkey = key
	modal.element.AddAttribute("aria-keyshortcuts", "Control+"+key+" Meta+"+key)
	modal.update()
	return modal
}

// Element returns the dialog element.
func (modal *ModalComponent) Element() *element.HtmlElement { return modal.element }

// Component returns the dialog for utility styles.
func (modal *ModalComponent) Component() *components.Comp { return &components.Comp{El: modal.element} }
