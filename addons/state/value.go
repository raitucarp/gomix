package state

// Expression is something a reaction reads: a value, or a fact about one,
// such as how many items a list holds.
type Expression interface {
	// expression is the hyperscript that reads it.
	expression() string
	// display is its text as the page is first written.
	display() string
}

// Value is a value a component holds: an expression with a starting value.
type Value interface {
	Expression
	// start is the hyperscript that gives the value its starting value.
	start() string
}

// place is where a value lives and what it is called there.
type place struct {
	name     string
	pageWide bool
}

// newPlace gives a value of kind a place of its own.
func newPlace(kind string) place {
	return place{name: generatedName(kind)}
}

// expression reads the value: ^name on the component that holds it, and
// $name in the page-wide store.
func (value place) expression() string {
	if value.pageWide {
		return "$" + value.name
	}
	return "^" + value.name
}

// starting sets the value to initial. A page-wide value is set only when
// it is not set yet, so a page the router swaps in keeps what the store
// already holds.
func (value place) starting(initial string) string {
	set := "set " + value.expression() + " to " + initial
	if value.pageWide {
		return "if " + value.expression() + " is null " + set + " end"
	}
	return set
}

// set changes the value to what the hyperscript given reads.
func (value place) set(to string) Change {
	return Change{command: "set " + value.expression() + " to " + to}
}
