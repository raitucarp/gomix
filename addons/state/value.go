package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// Value is a value kept on the page. It is a hyperscript expression, so
// every hyperscript command and operator can read it, and a place, so
// hyperscript's Set, Increment and the rest can write it.
type Value interface {
	hyperscript.Assignable
	// start is the command that gives the value its starting value.
	start() hyperscript.Command
}

// displayed is an expression with text to show before the page reads it.
type displayed interface {
	display() string
}

// place is where a value is kept: with the component that holds it, or
// in the page-wide store, and saved in the browser when saved names a
// key.
type place struct {
	variable hyperscript.Place
	pageWide bool
	saved    StorageKey
}

// newPlace keeps a value with the component that holds it.
func newPlace() place { return place{variable: hyperscript.DomVariable()} }

// acrossPage moves the value to the page-wide store.
func (value *place) acrossPage() {
	value.variable = hyperscript.GlobalVariable()
	value.pageWide = true
}

// HyperscriptExpression reads the value.
func (value *place) HyperscriptExpression() string {
	return value.variable.HyperscriptExpression()
}

// HyperscriptAssignable marks the value as one commands can write.
func (value *place) HyperscriptAssignable() {}

// Value is the value as a hyperscript value, for its operators, such as
// Equals or IsGreaterThan.
func (value *place) Value() hyperscript.Value { return value.variable.Value }

// starting gives the value initial. A saved value starts from what the
// browser keeps instead, when it keeps one. A page-wide value keeps what
// the store holds already, so a value outlives the page that set it.
func (value *place) starting(initial hyperscript.Expression) hyperscript.Command {
	set := hyperscript.Set(value.variable, initial)
	if value.saved != "" {
		set = value.fromStorage(set)
	}
	if value.pageWide {
		return hyperscript.If(value.variable.Equals(hyperscript.Null()), set)
	}
	return set
}

// set writes to into the value.
func (value *place) set(to hyperscript.Expression) hyperscript.Command {
	return hyperscript.Set(value.variable, to)
}
