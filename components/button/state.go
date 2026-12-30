package button

// Disabled keeps the button from being used: a native button is
// disabled, a link loses its address and is marked aria-disabled.
func (button *RootComponent) Disabled() *RootComponent {
	button.disabled = true
	button.render()
	return button
}

// Type sets what the button does inside a form; it is TypeButton unless
// set.
func (button *RootComponent) Type(buttonType Type) *RootComponent {
	button.buttonType = buttonType
	button.render()
	return button
}

// Name names the button's value in the submitted form.
func (button *RootComponent) Name(name string) *RootComponent {
	button.element.AddAttribute("name", name)
	return button
}

// Value is the value the button submits with its form.
func (button *RootComponent) Value(value string) *RootComponent {
	button.element.AddAttribute("value", value)
	return button
}
