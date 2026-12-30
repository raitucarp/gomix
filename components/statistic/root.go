package statistic

// RootComponent is a statistic.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a statistic holding its Label, its value (Value or ValueText)
// and any HelpText.
func Root(children ...IsComponent) *RootComponent {
	statistic := &RootComponent{element: Dl().Element()}
	recipe.Part(statistic.element, RootPart)
	for _, child := range children {
		statistic.element.Children(child.Element())
	}
	return statistic
}

// Size sets the statistic's size.
func (statistic *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(statistic.element, KeySize, string(size))
	return statistic
}

// Element returns the statistic's element.
func (statistic *RootComponent) Element() *HtmlElement { return statistic.element }

// Component returns the statistic for utility styles.
func (statistic *RootComponent) Component() *Comp { return &Comp{El: statistic.element} }
