package icon_button

import "github.com/raitucarp/gomix/components/button"

// Disabled keeps the button from being used.
func (icon *RootComponent) Disabled() *RootComponent {
	icon.button.Disabled()
	return icon
}

// Loading covers the icon with a spinner and makes the button busy and
// disabled.
func (icon *RootComponent) Loading() *RootComponent {
	icon.button.Loading()
	return icon
}

// Submit makes the button submit its form.
func (icon *RootComponent) Submit() *RootComponent {
	icon.button.Type(button.TypeSubmit)
	return icon
}

// AsLink renders the button as a link to href.
func (icon *RootComponent) AsLink(href string) *RootComponent {
	icon.button.AsLink(href)
	return icon
}
