package show

// ToggleComponent is a checkbox that switches a piece of Alpine state.
type ToggleComponent struct {
	element *HtmlElement
}

// Toggle renders a labelled checkbox bound to state, a plain name
// declared by a Scope or by the app's own Alpine data: checking it sets
// the state to true.
func Toggle(state State, label ...IsComponent) *ToggleComponent {
	input := Input().Type(CheckboxInputType).Element()
	recipe.Part(input, partToggleInput)
	Alpine(input).Model(string(state))

	element := Label(input).Element()
	recipe.Part(element, partToggle)
	for _, child := range elements(label) {
		element.Children(child)
	}
	return &ToggleComponent{element: element}
}

// Element returns the toggle's label element.
func (toggle *ToggleComponent) Element() *HtmlElement { return toggle.element }

// Component returns the toggle for utility styles.
func (toggle *ToggleComponent) Component() *Comp { return &Comp{El: toggle.element} }
