package show

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ToggleComponent is a checkbox that switches a piece of Alpine state.
type ToggleComponent struct {
	element *element.HtmlElement
}

// Toggle renders a labelled checkbox bound to state, a plain name
// declared by a Scope or by the app's own Alpine data: checking it sets
// the state to true.
func Toggle(state State, label ...components.IsComponent) *ToggleComponent {
	input := element.Input().Type(element.CheckboxInputType).Element()
	recipe.Part(input, partToggleInput)
	alpinejs.Alpine(input).Model(string(state))

	element := element.Label(input).Element()
	recipe.Part(element, partToggle)
	for _, child := range elements(label) {
		element.Children(child)
	}
	return &ToggleComponent{element: element}
}

// Element returns the toggle's label element.
func (toggle *ToggleComponent) Element() *element.HtmlElement { return toggle.element }

// Component returns the toggle for utility styles.
func (toggle *ToggleComponent) Component() *components.Comp {
	return &components.Comp{El: toggle.element}
}
