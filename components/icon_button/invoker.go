package icon_button

import (
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/element"
)

// CommandFor makes the button an invoker of the element with the id
// target, such as a dialog or a popover, which Command acts on.
func (icon *RootComponent) CommandFor(target string) *RootComponent {
	icon.button.CommandFor(element.ElementIdentifier(target))
	return icon
}

// Command sets what the button asks its CommandFor target to do.
func (icon *RootComponent) Command(command Command) *RootComponent {
	icon.button.Command(button.Command(command))
	return icon
}
