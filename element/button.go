package element

import "golang.org/x/net/html"

type TargetAction string

const (
	TargetActionHide   TargetAction = "hide"
	TargetActionShow   TargetAction = "show"
	TargetActionToggle TargetAction = "toggle"
)

type ButtonType string

const (
	ButtonTypeButton ButtonType = "button"
	ButtonTypeReset  ButtonType = "reset"
	ButtonTypeSubmit ButtonType = "submit"
)

type button struct {
	el *HtmlElement
}

func (b *button) Autofocus() *button {
	b.el.AddAttributeBool("autofocus")
	return b
}

func (b *button) Disabled() *button {
	b.el.AddAttributeBool("disabled")
	return b
}

func (b *button) Form(identifier ElementIdentifier) *button {
	b.el.AddAttribute("form", string(identifier))
	return b
}

// FormEncodingType says how the form's fields are encoded when this
// button sends it, in place of the form's own.
func (b *button) FormEncodingType(encoding EncType) *button {
	b.el.AddAttribute("formenctype", string(encoding))
	return b
}

// FormMethod says how this button sends the form, in place of the form's
// own method.
func (b *button) FormMethod(method FormMethod) *button {
	b.el.AddAttribute("formmethod", string(method))
	return b
}

func (b *button) FormNoValidate() *button {
	b.el.AddAttributeBool("formnovalidate")
	return b
}

func (b *button) FormTarget(target AnchorTarget) *button {
	b.el.AddAttribute("formtarget", string(target))
	return b
}

func (b *button) PopoverTarget(identifier ElementIdentifier) *button {
	b.el.AddAttribute("popovertarget", string(identifier))
	return b
}

func (b *button) PopoverTargetAction(target TargetAction) *button {
	b.el.AddAttribute("popovertargetaction", string(target))
	return b
}

func (b *button) Name(name string) *button {
	b.el.AddAttribute("name", name)
	return b
}

func (b *button) Type(buttonType ButtonType) *button {
	b.el.AddAttribute("type", string(buttonType))
	return b
}

func (b *button) Value(value string) *button {
	b.el.AddAttribute("value", value)
	return b
}

func (b *button) Component() {}

func (b *button) Element() *HtmlElement { return b.el }
func (b *button) Render() string        { return b.el.Render() }

func Button(children ...IsElement) *button {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "button",
		},
	}

	el.Children(children...)

	b := &button{el: el}
	return b
}

// ButtonCommand is an action a button performs on the element its
// CommandFor names. A custom command starts with two dashes, such as
// ButtonCommand("--rotate").
type ButtonCommand string

const (
	CommandShowModal     ButtonCommand = "show-modal"
	CommandClose         ButtonCommand = "close"
	CommandRequestClose  ButtonCommand = "request-close"
	CommandShowPopover   ButtonCommand = "show-popover"
	CommandHidePopover   ButtonCommand = "hide-popover"
	CommandTogglePopover ButtonCommand = "toggle-popover"
)

// Command sets the action the button performs on the element CommandFor
// names, without a script.
func (b *button) Command(command ButtonCommand) *button {
	b.el.AddAttribute("command", string(command))
	return b
}

// CommandFor sets the id of the element the button's command acts on.
func (b *button) CommandFor(identifier ElementIdentifier) *button {
	b.el.AddAttribute("commandfor", string(identifier))
	return b
}

// FormAction sets the address the form is sent to when this button sends
// it.
func (b *button) FormAction(url string) *button {
	b.el.AddAttribute("formaction", url)
	return b
}
