package empty_state

// RootComponent is an empty state.
type RootComponent struct {
	element *HtmlElement
}

// Root renders an empty state of parts: an Indicator, a Title, a
// Description and Actions, or any other content.
func Root(parts ...IsComponent) *RootComponent {
	element := Div().Element()
	recipe.Part(element, RootPart)
	content := Div().Element()
	recipe.Part(content, partContent)
	for _, part := range parts {
		content.Children(part.Element())
	}
	element.Children(content)
	return &RootComponent{element: element}
}

// Size sets the empty state's size.
func (empty *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(empty.element, KeySize, string(size))
	return empty
}

// Element returns the empty state's element.
func (empty *RootComponent) Element() *HtmlElement { return empty.element }

// Component returns the empty state for utility styles.
func (empty *RootComponent) Component() *Comp { return &Comp{El: empty.element} }
