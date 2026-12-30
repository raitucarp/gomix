package components

import "github.com/raitucarp/gomix/element"

// Match is the component of the first case whose value equals value, Go's
// switch where a component goes. Cases are typed to value's type:
//
//	Match(order.Status,
//		Case(Shipped, ShippedBanner()),
//		Case(Delivered, DeliveredBanner()),
//	).Otherwise(PendingBanner())
func Match[Value comparable](value Value, cases ...MatchCase[Value]) *MatchComponent[Value] {
	return &MatchComponent[Value]{value: value, cases: cases}
}

// Case is a case of Match: component, shown when Match's value equals
// value.
func Case[Value comparable](value Value, component IsComponent) MatchCase[Value] {
	return MatchCase[Value]{value: value, component: component}
}

// MatchCase is a case of Match.
type MatchCase[Value comparable] struct {
	value     Value
	component IsComponent
}

// MatchComponent is the component Match chooses.
type MatchComponent[Value comparable] struct {
	value     Value
	cases     []MatchCase[Value]
	otherwise IsComponent
}

// Otherwise is shown when no case matches. Without it, nothing is.
func (match *MatchComponent[Value]) Otherwise(component IsComponent) *MatchComponent[Value] {
	match.otherwise = component
	return match
}

// Element is the element of the chosen component.
func (match *MatchComponent[Value]) Element() *element.HtmlElement {
	return match.chosen().Element()
}

// chosen is the component of the first matching case, else Otherwise's.
func (match *MatchComponent[Value]) chosen() IsComponent {
	for _, matchCase := range match.cases {
		if matchCase.value == match.value {
			return matchCase.component
		}
	}
	if match.otherwise != nil {
		return match.otherwise
	}
	return nothing()
}
