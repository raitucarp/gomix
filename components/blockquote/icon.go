package blockquote

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/element"
)

// IconComponent is the quotation mark drawn before the quoted words.
type IconComponent struct {
	element *element.HtmlElement
}

// Icon renders a quotation mark. It is decorative and hidden from
// assistive technology.
func Icon() *IconComponent {
	element := glyph.Render(glyph.Quote)
	recipe.Part(element, partIcon)
	return &IconComponent{element: element}
}

// Element returns the icon's element.
func (icon *IconComponent) Element() *element.HtmlElement { return icon.element }
