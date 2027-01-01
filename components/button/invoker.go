package button

import "github.com/raitucarp/gomix/element"

// CommandFor makes the button an invoker of the element with the id
// target, such as a dialog or a popover, which Command acts on.
func (button *RootComponent) CommandFor(target element.ElementIdentifier) *RootComponent {
	button.element.AddAttribute("commandfor", string(target))
	return button
}

// Command sets what the button asks its CommandFor target to do.
func (button *RootComponent) Command(command Command) *RootComponent {
	button.element.AddAttribute("command", string(command))
	return button
}
