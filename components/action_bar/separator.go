package action_bar

import "github.com/raitucarp/gomix/element"

// SeparatorComponent is a line between groups of actions.
type SeparatorComponent struct {
	element *element.HtmlElement
}

// Separator renders a vertical line between groups of actions.
func Separator() *SeparatorComponent {
	tag := element.Span().Element()
	recipe.Part(tag, partSeparator)
	tag.RoleSeparator()
	tag.AriaOrientationVertical()
	return &SeparatorComponent{element: tag}
}

// Element returns the separator's element.
func (separator *SeparatorComponent) Element() *element.HtmlElement { return separator.element }
