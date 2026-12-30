package presence

// RootComponent is content that animates in and out.
type RootComponent struct {
	element  *HtmlElement
	state    State
	present  bool
	attached bool
}

// Root renders children, present while state is true.
func Root(state State, children ...IsComponent) *RootComponent {
	element := Div().Element()
	recipe.Part(element, RootPart)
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
func (presence *RootComponent) Element() *HtmlElement {
	if !presence.attached {
		presence.attached = true
		TransitionPresence(presence.element, Expr(presence.state), presence.present, TransitionClasses{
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
func (presence *RootComponent) Component() *Comp { return &Comp{El: presence.Element()} }
