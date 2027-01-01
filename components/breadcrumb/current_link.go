package breadcrumb

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// CurrentLink renders the last entry, the page the reader is on. It is not
// a link, and is marked as the current page for assistive technology.
func CurrentLink(children ...components.IsComponent) *ItemComponent {
	current := element.Span().Element()
	recipe.Part(current, partCurrentLink)
	current.Aria("current", "page")
	for _, child := range children {
		current.Children(child.Element())
	}
	return Item(current)
}
