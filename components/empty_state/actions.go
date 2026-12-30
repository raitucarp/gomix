package empty_state

// ActionsComponent holds an empty state's buttons.
type ActionsComponent struct {
	element *HtmlElement
}

// Actions renders a row of buttons or links that fill the empty space.
func Actions(children ...IsComponent) *ActionsComponent {
	element := Div().Element()
	recipe.Part(element, partActions)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ActionsComponent{element: element}
}

// Element returns the actions' element.
func (actions *ActionsComponent) Element() *HtmlElement { return actions.element }
