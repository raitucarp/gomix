package stat

// RootComponent is a stat.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a stat holding its Label, its value (Value or ValueText)
// and any HelpText.
func Root(children ...IsComponent) *RootComponent {
	stat := &RootComponent{element: Dl().Element()}
	recipe.Part(stat.element, RootPart)
	for _, child := range children {
		stat.element.Children(child.Element())
	}
	return stat
}

// Size sets the stat's size.
func (stat *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(stat.element, KeySize, string(size))
	return stat
}

// Element returns the stat's element.
func (stat *RootComponent) Element() *HtmlElement { return stat.element }

// Component returns the stat for utility styles.
func (stat *RootComponent) Component() *Comp { return &Comp{El: stat.element} }
