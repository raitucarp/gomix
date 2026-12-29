package em

// RootComponent is stressed emphasis within text.
type RootComponent struct {
	element *HtmlElement
}

// Root renders an em element holding children.
func Root(children ...IsComponent) *RootComponent {
	element := Span().Element()
	element.ChangeTagName("em")
	recipe.Part(element, RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Element returns the em element.
func (emphasis *RootComponent) Element() *HtmlElement { return emphasis.element }

// Component returns the emphasis for utility styles.
func (emphasis *RootComponent) Component() *Comp { return &Comp{El: emphasis.element} }
