package breadcrumb

import "golang.org/x/net/html"

// RootComponent is a breadcrumb: a navigation landmark holding the list of
// links.
type RootComponent struct {
	element   *HtmlElement
	list      *HtmlElement
	items     []*ItemComponent
	separator []IsComponent
	maxItems  int
}

// Root renders a breadcrumb of items, in order from the home page to the
// current page, with a separator between each two.
func Root(items ...*ItemComponent) *RootComponent {
	list := Ol().Element()
	recipe.Part(list, partList)
	element := Nav(list).Element()
	recipe.Part(element, RootPart)
	element.AriaTranslation("label", Messages.Breadcrumb())
	breadcrumb := &RootComponent{element: element, list: list, items: items}
	breadcrumb.arrange()
	return breadcrumb
}

// arrange lays the items out in the list, with separators between them and
// the middle items folded into an ellipsis past MaxItems.
func (breadcrumb *RootComponent) arrange() {
	node := breadcrumb.list.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	for index, item := range breadcrumb.shown() {
		if index > 0 {
			breadcrumb.list.Children(breadcrumb.newSeparator())
		}
		breadcrumb.list.Children(item.element)
	}
}

// shown returns the items to show: all of them, or with MaxItems the first
// one, an ellipsis and the last ones.
func (breadcrumb *RootComponent) shown() []*ItemComponent {
	limit := breadcrumb.maxItems
	if limit < 2 || len(breadcrumb.items) <= limit {
		return breadcrumb.items
	}
	shown := []*ItemComponent{breadcrumb.items[0], Ellipsis()}
	return append(shown, breadcrumb.items[len(breadcrumb.items)-(limit-1):]...)
}

// newSeparator returns a separator item, hidden from assistive technology.
func (breadcrumb *RootComponent) newSeparator() *HtmlElement {
	element := Li().Element()
	recipe.Part(element, partSeparator)
	element.Role("presentation")
	element.Aria("hidden", "true")
	if len(breadcrumb.separator) == 0 {
		element.Children(GlyphRender(GlyphChevronRight))
		return element
	}
	for _, child := range breadcrumb.separator {
		element.Children(CreateElementByNode(cloneNode(child.Element().GetNode())))
	}
	return element
}

// cloneNode copies a node and everything inside it, so one separator can
// be drawn between every two items.
func cloneNode(node *html.Node) *html.Node {
	clone := &html.Node{Type: node.Type, DataAtom: node.DataAtom, Data: node.Data, Namespace: node.Namespace}
	clone.Attr = append([]html.Attribute(nil), node.Attr...)
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		clone.AppendChild(cloneNode(child))
	}
	return clone
}

// Separator draws children between the items in place of the chevron, such
// as Text("/").
func (breadcrumb *RootComponent) Separator(children ...IsComponent) *RootComponent {
	breadcrumb.separator = children
	breadcrumb.arrange()
	return breadcrumb
}

// MaxItems shows at most count items: the first one, an ellipsis standing
// for the folded middle items, and the last ones.
func (breadcrumb *RootComponent) MaxItems(count int) *RootComponent {
	breadcrumb.maxItems = count
	breadcrumb.arrange()
	return breadcrumb
}

// Label names the navigation landmark for assistive technology; it is
// "Breadcrumb" by default.
func (breadcrumb *RootComponent) Label(label string) *RootComponent {
	breadcrumb.element.Aria("label", label)
	return breadcrumb
}

// Variant sets the breadcrumb's look.
func (breadcrumb *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(breadcrumb.element, KeyVariant, string(variant))
	return breadcrumb
}

// Size sets the breadcrumb's size.
func (breadcrumb *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(breadcrumb.element, KeySize, string(size))
	return breadcrumb
}

// Palette sets the colours of the links and the focus ring.
func (breadcrumb *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(breadcrumb.element, palette)
	return breadcrumb
}

// Element returns the breadcrumb's element.
func (breadcrumb *RootComponent) Element() *HtmlElement { return breadcrumb.element }

// Component returns the breadcrumb for utility styles.
func (breadcrumb *RootComponent) Component() *Comp { return &Comp{El: breadcrumb.element} }
