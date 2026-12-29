package command

// SeparatorComponent is a line between commands or groups.
type SeparatorComponent struct {
	element *HtmlElement
}

// Separator renders a line between commands or groups. It hides while the
// user is typing, since filtering leaves the groups it divides apart.
func Separator() *SeparatorComponent {
	element := Div().Element()
	recipe.Part(element, partSeparator)
	element.Role("separator")
	return &SeparatorComponent{element: element}
}

// Element returns the separator's element.
func (separator *SeparatorComponent) Element() *HtmlElement { return separator.element }
