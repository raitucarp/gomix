package command

// ModalComponent is a dialog element holding a command palette.
type ModalComponent struct {
	element *HtmlElement
	options dialogOptions
}

// Modal puts a command palette in a modal dialog element, closed until a
// ModalTrigger or its Hotkey opens it. Clicking outside it or pressing
// Escape closes it, and running a command closes it too; closing empties
// the palette's input.
func Modal(palette *RootComponent) *ModalComponent {
	recipe.Set(palette.element, KeyVariant, string(Plain))
	palette.input.AddAttributeBool("autofocus")
	element := Dialog(palette.element).Element()
	recipe.Part(element, partModal)
	element.Id(palette.identifier)
	element.AddAttribute("closedby", "any")
	element.AriaTranslation("label", Messages.CommandPalette())
	dialogBinding.Bind(element)
	modal := &ModalComponent{element: element}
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
func (modal *ModalComponent) Element() *HtmlElement { return modal.element }

// Component returns the dialog for utility styles.
func (modal *ModalComponent) Component() *Comp { return &Comp{El: modal.element} }
