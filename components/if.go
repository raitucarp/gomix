package components

import "github.com/raitucarp/gomix/element"

// If is component when condition holds, and nothing otherwise. It writes
// no element of its own, so it goes anywhere a component goes:
//
//	Stack(If(user.Admin, AdminBar()), Content())
func If(condition bool, component IsComponent) IsComponent {
	if condition {
		return component
	}
	return nothing()
}

// IfElse is whenTrue when condition holds, and whenFalse otherwise.
func IfElse(condition bool, whenTrue IsComponent, whenFalse IsComponent) IsComponent {
	if condition {
		return whenTrue
	}
	return whenFalse
}

// When builds the component only when condition holds, for one that is
// costly to build or cannot be built otherwise, such as one that reads a
// pointer that may be nil.
func When(condition bool, build func() IsComponent) IsComponent {
	if condition {
		return build()
	}
	return nothing()
}

// nothing is a component that renders nothing.
func nothing() IsComponent {
	return element.Fragment()
}
