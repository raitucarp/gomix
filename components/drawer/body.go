package drawer

// BodyComponent holds the main content of the drawer.
type BodyComponent struct {
	element *HtmlElement
}

// Body renders the main content of the drawer.
func Body(children ...IsComponent) *BodyComponent {
	element := Div().Element()
	recipe.Part(element, partBody)
	appendChildren(element, children)
	return &BodyComponent{element: element}
}

// Element returns the body's element.
func (body *BodyComponent) Element() *HtmlElement { return body.element }

// Component returns the body for utility styles.
func (body *BodyComponent) Component() *Comp { return &Comp{El: body.element} }
