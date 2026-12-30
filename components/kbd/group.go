package kbd

// GroupComponent is a key combination: keys pressed together.
type GroupComponent struct {
	element    *HtmlElement
	keys       []*RootComponent
	separators []*HtmlElement
}

// Group renders keys as one combination, with a plus sign between them.
// Its options apply to every key.
func Group(keys ...*RootComponent) *GroupComponent {
	element := Span().Element()
	element.ChangeTagName("kbd")
	recipe.Part(element, partGroup)
	group := &GroupComponent{element: element, keys: keys}
	for index, key := range keys {
		if index > 0 {
			separator := Span(Text(defaultSeparator)).Element()
			recipe.Part(separator, partSeparator)
			group.separators = append(group.separators, separator)
			element.Children(separator)
		}
		element.Children(key.element)
	}
	return group
}

// Separator replaces the plus sign written between the keys, for example
// with "then" for keys pressed one after another.
func (group *GroupComponent) Separator(separator string) *GroupComponent {
	for _, element := range group.separators {
		node := element.GetNode()
		for node.FirstChild != nil {
			node.RemoveChild(node.FirstChild)
		}
		element.Children(Text(separator))
	}
	return group
}

// Variant sets the look of every key.
func (group *GroupComponent) Variant(variant Variant) *GroupComponent {
	for _, key := range group.keys {
		key.Variant(variant)
	}
	return group
}

// Size sets the size of every key.
func (group *GroupComponent) Size(size Size) *GroupComponent {
	for _, key := range group.keys {
		key.Size(size)
	}
	return group
}

// Palette sets the colours of every key and of the separators.
func (group *GroupComponent) Palette(palette Palette) *GroupComponent {
	SetPalette(group.element, palette)
	for _, key := range group.keys {
		key.Palette(palette)
	}
	return group
}

// Element returns the group's element.
func (group *GroupComponent) Element() *HtmlElement { return group.element }
