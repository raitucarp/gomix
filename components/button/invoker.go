package button

// CommandFor makes the button an invoker of the element with the id
// target, such as a dialog or a popover, which Command acts on.
func (button *RootComponent) CommandFor(target string) *RootComponent {
	button.element.AddAttribute("commandfor", target)
	return button
}

// Command sets what the button asks its CommandFor target to do.
func (button *RootComponent) Command(command Command) *RootComponent {
	button.element.AddAttribute("command", string(command))
	return button
}
