package statistic

// HelpTextComponent is the context under a statistic's value, such as the
// period it covers or how it changed.
type HelpTextComponent struct {
	element *HtmlElement
}

// HelpText renders the context under a statistic's value.
func HelpText(children ...IsComponent) *HelpTextComponent {
	element := Div().Element()
	element.ChangeTagName("dd")
	recipe.Part(element, partHelpText)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &HelpTextComponent{element: element}
}

// Element returns the help text's element.
func (help *HelpTextComponent) Element() *HtmlElement { return help.element }
