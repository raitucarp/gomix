package toolbar

import "github.com/raitucarp/gomix/element"

// SeparatorComponent is a line between groups of controls.
type SeparatorComponent struct {
	element *element.HtmlElement
}

// Separator renders a line across the toolbar. It is not focusable.
func Separator() *SeparatorComponent {
	tag := element.Div().Element()
	recipe.Part(tag, partSeparator)
	tag.RoleSeparator()
	return &SeparatorComponent{element: tag}
}

// Element returns the separator's element.
func (separator *SeparatorComponent) Element() *element.HtmlElement { return separator.element }
