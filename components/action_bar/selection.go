package action_bar

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// SelectionComponent tells how many items are selected.
type SelectionComponent struct {
	element *element.HtmlElement
}

// Selection renders the text that tells how many items are selected, such
// as a selection count followed by " selected". It is a live region, so
// screen readers announce changes.
func Selection(children ...components.IsComponent) *SelectionComponent {
	element := element.Output().Element()
	recipe.Part(element, partSelection)
	element.Aria("live", "polite")
	for _, child := range children {
		element.Children(child.Element())
	}
	return &SelectionComponent{element: element}
}

// Element returns the selection's element.
func (selection *SelectionComponent) Element() *element.HtmlElement { return selection.element }
