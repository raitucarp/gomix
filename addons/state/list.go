package state

// ListValue is a list of items a component holds, such as the things in a
// cart. Items are written for the page as JSON.
type ListValue[Item any] struct {
	place
}

// List declares a list called name, starting empty.
func List[Item any](name string) *ListValue[Item] {
	return &ListValue[Item]{place: newPlace(name)}
}

// AcrossPage puts the list in the page-wide store.
func (list *ListValue[Item]) AcrossPage() *ListValue[Item] {
	list.pageWide = true
	return list
}

// Append adds item at the end of the list.
func (list *ListValue[Item]) Append(item Item) Change {
	return Change{command: "call " + list.expression() + ".push(" + literal(item) + ")"}
}

// Remove takes every item equal to item out of the list.
func (list *ListValue[Item]) Remove(item Item) Change {
	return list.set(list.expression() + `.filter(\ held -> JSON.stringify(held) != JSON.stringify(` + literal(item) + `))`)
}

// Clear empties the list.
func (list *ListValue[Item]) Clear() Change { return list.set("[]") }

// Count is how many items the list holds.
func (list *ListValue[Item]) Count() Expression { return count{list: list.place} }

func (list *ListValue[Item]) start() string   { return list.starting("[]") }
func (list *ListValue[Item]) display() string { return "" }

// count is how many items a list holds.
type count struct {
	list place
}

func (count count) expression() string { return count.list.expression() + ".length" }
func (count count) display() string    { return "0" }
