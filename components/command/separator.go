package command

import "github.com/raitucarp/gomix/element"

// SeparatorComponent is a line between commands or groups.
type SeparatorComponent struct {
	element *element.HtmlElement
}

// Separator renders a line between commands or groups. It hides while the
// user is typing, since filtering leaves the groups it divides apart.
func Separator() *SeparatorComponent {
	element := element.Div().Element()
	recipe.Part(element, partSeparator)
	element.Role("separator")
	return &SeparatorComponent{element: element}
}

// Element returns the separator's element.
func (separator *SeparatorComponent) Element() *element.HtmlElement { return separator.element }
