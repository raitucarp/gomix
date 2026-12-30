package action_bar

// SelectionComponent tells how many items are selected.
type SelectionComponent struct {
	element *HtmlElement
}

// Selection renders the text that tells how many items are selected, such
// as a selection count followed by " selected". It is a live region, so
// screen readers announce changes.
func Selection(children ...IsComponent) *SelectionComponent {
	element := Output().Element()
	recipe.Part(element, partSelection)
	element.Aria("live", "polite")
	for _, child := range children {
		element.Children(child.Element())
	}
	return &SelectionComponent{element: element}
}

// Element returns the selection's element.
func (selection *SelectionComponent) Element() *HtmlElement { return selection.element }
