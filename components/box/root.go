package box

// RootComponent is a box.
type RootComponent struct {
	element *HtmlElement
}

// Root renders a box around children.
func Root(children ...IsComponent) *RootComponent {
	box := &RootComponent{element: Div().Element()}
	recipe.Part(box.element, RootPart)
	for _, child := range children {
		box.element.Children(child.Element())
	}
	return box
}

// As renders the box as another element, such as a section or an aside,
// so the page keeps its meaning.
func (box *RootComponent) As(tag Tag) *RootComponent {
	box.element.ChangeTagName(string(tag))
	return box
}

// Style applies utility styles to the box, as in
// Style(Px(4), Py(3), BgColor(TokenBackgroundMuted)).
func (box *RootComponent) Style(props ...ApplyProp) *RootComponent {
	box.element.Style(props...)
	return box
}

// Element returns the box's element.
func (box *RootComponent) Element() *HtmlElement { return box.element }

// Component returns the box for utility styles.
func (box *RootComponent) Component() *Comp { return &Comp{El: box.element} }
