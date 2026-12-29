package floating_panel

// BodyComponent is the panel's main content, which scrolls.
type BodyComponent struct {
	element *HtmlElement
}

// Body renders the panel's main content. It scrolls when it is taller
// than the panel and hides while the panel is minimized.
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
