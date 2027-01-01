package hyperscript

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// Element is component, wherever it is on the page. A component with no
// id is given one of its own, so the page never depends on an id typed in
// two places.
func Element(component components.IsComponent) Value {
	return plain("#{" + quote(idOf(component)) + "}")
}

// idOf is the id of component, given one when it has none.
func idOf(component components.IsComponent) string {
	tag := component.Element()
	id := tag.GetAttribute("id")
	if id == "" {
		id = GeneratedName("Element")
		tag.Id(element.ElementIdentifier(id))
	}
	return id
}

// ClassName is a CSS class hyperscript adds, removes, toggles and takes.
type ClassName string

// NewClass declares a class of its own, for a script to put on elements
// and a stylesheet to style through Name.
func NewClass() ClassName { return ClassName(GeneratedName("Class")) }

// Name is the class as a stylesheet and an element's class attribute
// write it.
func (class ClassName) Name() string { return string(class) }

// HyperscriptExpression reads every element with the class.
func (class ClassName) HyperscriptExpression() string { return "." + string(class) }

// Query is every element selector picks.
func Query(selector Selector) Value { return plain(selector.query()) }

// Attribute is an attribute of the element the script belongs to; Of
// reads it on another.
func Attribute(attribute AttributeName) AttributeReference {
	return AttributeReference{Place: place("@" + string(attribute)), name: attribute}
}

// AttributeReference is an attribute, read, written, added and removed.
type AttributeReference struct {
	Place
	name AttributeName
}

// Of is the attribute on target.
func (attribute AttributeReference) Of(target Expression) Place {
	return place("@" + string(attribute.name) + " of " + operand(target))
}

// Equal is the attribute with value, for Add, Remove, Toggle and Take.
func (attribute AttributeReference) Equal(value string) Value {
	return plain("@" + string(attribute.name) + "=" + quote(value))
}

// Style is a style of the element the script belongs to; Of reads it on
// another.
func Style(property StyleProperty) StyleReference {
	return StyleReference{Place: place("*" + string(property)), property: property}
}

// StyleReference is a style, read and written.
type StyleReference struct {
	Place
	property StyleProperty
}

// Of is the style on target.
func (style StyleReference) Of(target Expression) Place {
	return place("*" + string(style.property) + " of " + operand(target))
}

// ComputedStyle is the style the browser has worked out for the element
// the script belongs to, from all its stylesheets.
func ComputedStyle(property StyleProperty) Value {
	return plain("*computed-" + string(property))
}

// Closest is the nearest element selector picks, starting from the
// element the script belongs to and going up through its ancestors.
func Closest(selector Selector) ClosestReference {
	return ClosestReference{Value: plain("closest " + selector.query()), selector: selector}
}

// ClosestReference is the nearest ancestor a selector picks.
type ClosestReference struct {
	Value
	selector Selector
	parent   bool
}

// Parent starts the search from the element's parent, so the element
// itself is never the answer.
func (closest ClosestReference) Parent() ClosestReference {
	closest.parent = true
	closest.Value = plain("closest parent " + closest.selector.query())
	return closest
}

// To starts the search from start instead.
func (closest ClosestReference) To(start Expression) Value {
	return plain(closest.source + " to " + operand(start))
}

// Next is the next element after the element the script belongs to that
// selector picks, in the order of the page.
func Next(selector Selector) RelativeReference {
	return RelativeReference{Value: plain("next " + selector.query())}
}

// Previous is the element before the element the script belongs to that
// selector picks, in the order of the page.
func Previous(selector Selector) RelativeReference {
	return RelativeReference{Value: plain("previous " + selector.query())}
}

// RelativeReference is an element found by its place in the page.
type RelativeReference struct {
	Value
}

// From starts from start instead.
func (relative RelativeReference) From(start Expression) RelativeReference {
	return RelativeReference{Value: plain(relative.source + " from " + operand(start))}
}

// Within looks only inside container.
func (relative RelativeReference) Within(container Expression) RelativeReference {
	return RelativeReference{Value: plain(relative.source + " within " + operand(container))}
}

// Wrapping goes back to the start after the last element, or to the end
// before the first.
func (relative RelativeReference) Wrapping() RelativeReference {
	return RelativeReference{Value: plain(relative.source + " with wrapping")}
}

// First is the first item of collection, or the first child of an
// element.
func First(collection Expression) Value { return plain("first of " + operand(collection)) }

// Last is the last item of collection, or the last child of an element.
func Last(collection Expression) Value { return plain("last of " + operand(collection)) }

// Random is an item of collection picked at random.
func Random(collection Expression) Value { return plain("random of " + operand(collection)) }
