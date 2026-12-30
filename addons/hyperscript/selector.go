package hyperscript

import (
	"strings"

	"github.com/raitucarp/gomix/components"
)

// Pseudo is a CSS pseudo-class, a state an element can be in.
type Pseudo string

// The pseudo-classes selectors most often test.
const (
	PseudoActive       Pseudo = "active"
	PseudoChecked      Pseudo = "checked"
	PseudoDisabled     Pseudo = "disabled"
	PseudoEmpty        Pseudo = "empty"
	PseudoEnabled      Pseudo = "enabled"
	PseudoFirstChild   Pseudo = "first-child"
	PseudoFocus        Pseudo = "focus"
	PseudoFocusVisible Pseudo = "focus-visible"
	PseudoFocusWithin  Pseudo = "focus-within"
	PseudoHover        Pseudo = "hover"
	PseudoInvalid      Pseudo = "invalid"
	PseudoLastChild    Pseudo = "last-child"
	PseudoOpen         Pseudo = "open"
	PseudoPlaceholder  Pseudo = "placeholder-shown"
	PseudoRequired     Pseudo = "required"
	PseudoValid        Pseudo = "valid"
	PseudoVisited      Pseudo = "visited"
)

// Selector picks elements, as CSS does, built from tags, classes,
// attributes and states rather than written as text.
type Selector struct {
	written string
}

// Tagged selects elements of tag.
func Tagged(tag Tag) Selector { return Selector{written: string(tag)} }

// AnyElement selects every element.
func AnyElement() Selector { return Selector{written: "*"} }

// SelectorOf selects component, giving it an id of its own when it has
// none.
func SelectorOf(component components.IsComponent) Selector {
	return Selector{written: "#" + idOf(component)}
}

// WithClass narrows the selector to elements with class.
func (selector Selector) WithClass(class ClassName) Selector {
	return Selector{written: selector.written + "." + string(class)}
}

// WithAttribute narrows the selector to elements that have attribute.
func (selector Selector) WithAttribute(attribute AttributeName) Selector {
	return Selector{written: selector.written + "[" + string(attribute) + "]"}
}

// WithAttributeValue narrows the selector to elements whose attribute is
// value.
func (selector Selector) WithAttributeValue(attribute AttributeName, value string) Selector {
	return Selector{written: selector.written + "[" + string(attribute) + "=" + quote(value) + "]"}
}

// In narrows the selector to elements in state.
func (selector Selector) In(state Pseudo) Selector {
	return Selector{written: selector.written + ":" + string(state)}
}

// Not narrows the selector to elements that other does not select.
func (selector Selector) Not(other Selector) Selector {
	return Selector{written: selector.written + ":not(" + other.written + ")"}
}

// Inside narrows the selector to elements somewhere inside what ancestor
// selects.
func (selector Selector) Inside(ancestor Selector) Selector {
	return Selector{written: ancestor.written + " " + selector.written}
}

// ChildOf narrows the selector to elements directly inside what parent
// selects.
func (selector Selector) ChildOf(parent Selector) Selector {
	return Selector{written: parent.written + " > " + selector.written}
}

// Or widens the selector to the elements other selects as well.
func (selector Selector) Or(other Selector) Selector {
	return Selector{written: selector.written + ", " + other.written}
}

// query writes the selector as a hyperscript query, <selector/>. Spaces
// are fine inside it; a closing angle bracket is not, so a child
// combinator is written with spaces around it.
func (selector Selector) query() string {
	return "<" + strings.TrimSpace(selector.written) + "/>"
}
