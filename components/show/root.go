package show

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is content shown on a condition.
type RootComponent struct {
	condition bool
	content   []components.IsComponent
	fallback  []components.IsComponent
	state     State
}

// Root shows children when condition is true.
func Root(condition bool, children ...components.IsComponent) *RootComponent {
	return &RootComponent{condition: condition, content: children}
}

// Fallback shows children when the condition is false.
func (show *RootComponent) Fallback(children ...components.IsComponent) *RootComponent {
	show.fallback = children
	return show
}

// Bind lets Alpine state decide in the browser which branch shows. Both
// branches are rendered: the content with x-show, the fallback hidden by
// the root's data-state.
func (show *RootComponent) Bind(state State) *RootComponent {
	show.state = state
	return show
}

// Element returns the branch the condition chooses or, when bound to
// Alpine state, both branches in their wrappers.
func (show *RootComponent) Element() *element.HtmlElement {
	if show.state == "" {
		branch := show.fallback
		if show.condition {
			branch = show.content
		}
		return element.Fragment(elements(branch)...).Element()
	}
	return show.bound()
}

// bound renders both branches, switched by the Alpine state.
func (show *RootComponent) bound() *element.HtmlElement {
	content := element.Div(elements(show.content)...).Element()
	recipe.Part(content, partContent)
	alpinejs.Alpine(content).Show(string(show.state))

	fallback := element.Div(elements(show.fallback)...).Element()
	recipe.Part(fallback, partFallback)

	root := element.Div(content, fallback).Element()
	recipe.Part(root, ui.RootPart)
	behavior.BindState(root, behavior.Expr(show.state))
	if show.condition {
		root.AddAttribute("data-state", stateOpen)
	} else {
		root.AddAttribute("data-state", stateClosed)
		alpinejs.Alpine(content).Cloak()
	}
	return root
}

// elements returns the elements of components.
func elements(components []components.IsComponent) []element.IsElement {
	list := make([]element.IsElement, len(components))
	for index, component := range components {
		list[index] = component.Element()
	}
	return list
}

// Component returns the show for utility styles.
func (show *RootComponent) Component() *components.Comp { return &components.Comp{El: show.Element()} }
