package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// ListValue is a list of items kept on the page. Items are written as
// JSON, so struct tags name their fields.
type ListValue[Item any] struct {
	place
}

// List keeps an empty list on the page.
func List[Item any]() *ListValue[Item] {
	return &ListValue[Item]{place: newPlace()}
}

// AcrossPage keeps the list in the page-wide store.
func (list *ListValue[Item]) AcrossPage() *ListValue[Item] {
	list.acrossPage()
	return list
}

// Append adds item at the end of the list.
func (list *ListValue[Item]) Append(item Item) hyperscript.Command {
	return hyperscript.Call(list.Value().Method(hyperscript.MethodPush, hyperscript.Json(item)))
}

// Remove takes every item equal to item out of the list.
func (list *ListValue[Item]) Remove(item Item) hyperscript.Command {
	written := hyperscript.JsonNamespace().Method(hyperscript.MethodStringify, hyperscript.Json(item))
	return list.set(list.Value().Method(hyperscript.MethodFilter, hyperscript.Lambda(func(held hyperscript.Value) hyperscript.Expression {
		return hyperscript.JsonNamespace().Method(hyperscript.MethodStringify, held).NotEquals(written)
	})))
}

// Clear empties the list.
func (list *ListValue[Item]) Clear() hyperscript.Command { return list.set(hyperscript.Array()) }

// Count is how many items the list holds.
func (list *ListValue[Item]) Count() hyperscript.Expression {
	return count{Value: list.Value().Property(hyperscript.PropertyLength).Value}
}

func (list *ListValue[Item]) start() hyperscript.Command { return list.starting(hyperscript.Array()) }

func (list *ListValue[Item]) display() string { return "" }

// count is how many items a list holds, shown as 0 before the page reads
// it.
type count struct {
	hyperscript.Value
}

func (count count) display() string { return "0" }
