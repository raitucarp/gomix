package menu

// SeparatorComponent is a line between items.
type SeparatorComponent struct {
	element *HtmlElement
}

// Separator renders a line between groups of items.
func Separator() *SeparatorComponent {
	element := Hr().Element()
	recipe.Part(element, partSeparator)
	return &SeparatorComponent{element: element}
}

// Element returns the separator's element.
func (separator *SeparatorComponent) Element() *HtmlElement { return separator.element }
