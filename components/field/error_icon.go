package field

// ErrorIconComponent is the warning sign an error text can start with.
type ErrorIconComponent struct {
	element *HtmlElement
}

// ErrorIcon renders a warning sign for an error text, sized to its text.
func ErrorIcon() *ErrorIconComponent {
	element := GlyphRender(GlyphError)
	recipe.Part(element, partErrorIcon)
	return &ErrorIconComponent{element: element}
}

// Element returns the icon's element.
func (icon *ErrorIconComponent) Element() *HtmlElement { return icon.element }
