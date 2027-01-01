package menu

import "github.com/raitucarp/gomix/element"

// SeparatorComponent is a line between items.
type SeparatorComponent struct {
	element *element.HtmlElement
}

// Separator renders a line between groups of items.
func Separator() *SeparatorComponent {
	element := element.Hr().Element()
	recipe.Part(element, partSeparator)
	return &SeparatorComponent{element: element}
}

// Element returns the separator's element.
func (separator *SeparatorComponent) Element() *element.HtmlElement { return separator.element }
