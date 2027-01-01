package behavior

import "github.com/raitucarp/gomix/element"

// InvokerCommand is a command a button runs on the element it controls,
// as with the HTML command attribute.
type InvokerCommand string

const (
	CommandShowModal     InvokerCommand = "show-modal"
	CommandClose         InvokerCommand = "close"
	CommandRequestClose  InvokerCommand = "request-close"
	CommandTogglePopover InvokerCommand = "toggle-popover"
	CommandShowPopover   InvokerCommand = "show-popover"
	CommandHidePopover   InvokerCommand = "hide-popover"
)

// Invoke makes button run command on the element whose id is target,
// through the commandfor and command attributes, so it works without
// script where browsers support invoker commands. Elsewhere the shared
// invoker fallback script runs the command.
func Invoke(button *element.HtmlElement, target element.ElementIdentifier, command InvokerCommand) {
	button.AddAttribute("commandfor", string(target))
	button.AddAttribute("command", string(command))
}
