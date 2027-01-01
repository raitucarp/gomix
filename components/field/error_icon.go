package field

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// ErrorIconComponent is the warning sign an error text can start with.
type ErrorIconComponent struct {
	element *element.HtmlElement
}

// ErrorIcon renders a warning sign for an error text, sized to its text.
func ErrorIcon() *ErrorIconComponent {
	element := glyph.Render(ui.GlyphError)
	recipe.Part(element, partErrorIcon)
	return &ErrorIconComponent{element: element}
}

// Element returns the icon's element.
func (icon *ErrorIconComponent) Element() *element.HtmlElement { return icon.element }
