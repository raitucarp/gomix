package presence

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is content that animates in and out.
type RootComponent struct {
	element  *element.HtmlElement
	state    State
	present  bool
	attached bool
}

// Root renders children, present while state is true.
func Root(state State, children ...components.IsComponent) *RootComponent {
	element := element.Div().Element()
	recipe.Part(element, ui.RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element, state: state}
}

// Present shows the content before Alpine starts, for state that starts
// out true. Otherwise the content is hidden until the state is true.
func (presence *RootComponent) Present() *RootComponent {
	presence.present = true
	return presence
}

// Animation sets how the content enters and leaves.
func (presence *RootComponent) Animation(animation Animation) *RootComponent {
	recipe.Set(presence.element, keyAnimation, string(animation))
	return presence
}

// Speed sets how long the animation takes.
func (presence *RootComponent) Speed(speed Speed) *RootComponent {
	recipe.Set(presence.element, keySpeed, string(speed))
	return presence
}

// Element returns the content's element, with its transition.
func (presence *RootComponent) Element() *element.HtmlElement {
	if !presence.attached {
		presence.attached = true
		behavior.TransitionPresence(presence.element, behavior.Expr(presence.state), presence.present, behavior.TransitionClasses{
			Enter:      recipe.ClassOf(partEnter),
			EnterStart: recipe.ClassOf(partAway),
			EnterEnd:   recipe.ClassOf(partHere),
			Leave:      recipe.ClassOf(partLeave),
			LeaveStart: recipe.ClassOf(partHere),
			LeaveEnd:   recipe.ClassOf(partAway),
		})
	}
	return presence.element
}

// Component returns the content for utility styles.
func (presence *RootComponent) Component() *components.Comp {
	return &components.Comp{El: presence.Element()}
}
