package blockquote

// IconComponent is the quotation mark drawn before the quoted words.
type IconComponent struct {
	element *HtmlElement
}

// Icon renders a quotation mark. It is decorative and hidden from
// assistive technology.
func Icon() *IconComponent {
	element := GlyphRender(Quote)
	recipe.Part(element, partIcon)
	return &IconComponent{element: element}
}

// Element returns the icon's element.
func (icon *IconComponent) Element() *HtmlElement { return icon.element }
