package download_button

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a download button.
type RootComponent struct {
	button   *button.RootComponent
	fileName string
	url      string
	data     []byte
	mimeType MimeType
}

// Root renders a button, labelled by children, that saves a file named
// fileName. Give it what to save with URL, Data or Text.
func Root(fileName string, children ...components.IsComponent) *RootComponent {
	download := &RootComponent{button: button.Root(children...), fileName: fileName, mimeType: MimeTypeBinary}
	download.render()
	return download
}

// Variant sets the button's look.
func (download *RootComponent) Variant(variant Variant) *RootComponent {
	download.button.Variant(button.Variant(variant))
	return download
}

// Size sets the button's size.
func (download *RootComponent) Size(size Size) *RootComponent {
	download.button.Size(button.Size(size))
	return download
}

// Palette sets the button's colours.
func (download *RootComponent) Palette(palette ui.Palette) *RootComponent {
	download.button.Palette(palette)
	return download
}

// StartIcon puts an icon before the label.
func (download *RootComponent) StartIcon(icon components.IsComponent) *RootComponent {
	download.button.StartIcon(icon)
	return download
}

// EndIcon puts an icon after the label.
func (download *RootComponent) EndIcon(icon components.IsComponent) *RootComponent {
	download.button.EndIcon(icon)
	return download
}

// Disabled keeps the file from being downloaded.
func (download *RootComponent) Disabled() *RootComponent {
	download.button.Disabled()
	return download
}

// Element returns the button's element.
func (download *RootComponent) Element() *element.HtmlElement { return download.button.Element() }

// Component returns the button for utility styles.
func (download *RootComponent) Component() *components.Comp { return download.button.Component() }
