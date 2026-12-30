package button

// AsLink renders the button as a link to href that looks like a button,
// for navigation rather than actions.
func (button *RootComponent) AsLink(href string) *RootComponent {
	button.link = true
	button.href = href
	button.render()
	return button
}
