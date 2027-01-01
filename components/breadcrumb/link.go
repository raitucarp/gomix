package breadcrumb

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// Link renders an entry linking to an ancestor page at address. Its
// children are the link's text, and may start with an icon.
func Link(address string, children ...components.IsComponent) *ItemComponent {
	link := element.A().Href(address).Element()
	recipe.Part(link, partLink)
	for _, child := range children {
		link.Children(child.Element())
	}
	return Item(link)
}
