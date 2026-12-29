package download_trigger

// RootComponent is a download trigger.
type RootComponent struct {
	button   *ButtonRootComponent
	fileName string
	url      string
	data     []byte
	mimeType MimeType
}

// Root renders a button, labelled by children, that saves a file named
// fileName. Give it what to save with URL, Data or Text.
func Root(fileName string, children ...IsComponent) *RootComponent {
	download := &RootComponent{button: Button(children...), fileName: fileName, mimeType: MimeTypeBinary}
	download.render()
	return download
}

// Variant sets the button's look.
func (download *RootComponent) Variant(variant Variant) *RootComponent {
	download.button.Variant(ButtonVariant(variant))
	return download
}

// Size sets the button's size.
func (download *RootComponent) Size(size Size) *RootComponent {
	download.button.Size(ButtonSize(size))
	return download
}

// Palette sets the button's colours.
func (download *RootComponent) Palette(palette Palette) *RootComponent {
	download.button.Palette(palette)
	return download
}

// StartIcon puts an icon before the label.
func (download *RootComponent) StartIcon(icon IsComponent) *RootComponent {
	download.button.StartIcon(icon)
	return download
}

// EndIcon puts an icon after the label.
func (download *RootComponent) EndIcon(icon IsComponent) *RootComponent {
	download.button.EndIcon(icon)
	return download
}

// Disabled keeps the file from being downloaded.
func (download *RootComponent) Disabled() *RootComponent {
	download.button.Disabled()
	return download
}

// Element returns the trigger's element.
func (download *RootComponent) Element() *HtmlElement { return download.button.Element() }

// Component returns the trigger for utility styles.
func (download *RootComponent) Component() *Comp { return download.button.Component() }
