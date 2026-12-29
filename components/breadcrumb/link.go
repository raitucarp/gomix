package breadcrumb

// Link renders an entry linking to an ancestor page at address. Its
// children are the link's text, and may start with an icon.
func Link(address string, children ...IsComponent) *ItemComponent {
	link := A().Href(address).Element()
	recipe.Part(link, partLink)
	for _, child := range children {
		link.Children(child.Element())
	}
	return Item(link)
}
