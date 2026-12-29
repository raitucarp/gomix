package action_bar

// SeparatorComponent is a line between groups of actions.
type SeparatorComponent struct {
	element *HtmlElement
}

// Separator renders a vertical line between groups of actions.
func Separator() *SeparatorComponent {
	element := Span().Element()
	recipe.Part(element, partSeparator)
	element.Role("separator")
	element.Aria("orientation", "vertical")
	return &SeparatorComponent{element: element}
}

// Element returns the separator's element.
func (separator *SeparatorComponent) Element() *HtmlElement { return separator.element }
