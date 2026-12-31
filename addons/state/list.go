package state

import (
	"strconv"

	"github.com/raitucarp/gomix/addons/hyperscript"
)

// ListValue is a list of items kept on the page. Items are written as
// JSON, so struct tags name their fields.
type ListValue[Item any] struct {
	place
	items []Item
}

// List keeps a list on the page, starting with items, or empty.
func List[Item any](items ...Item) *ListValue[Item] {
	return &ListValue[Item]{place: newPlace(), items: items}
}

// AcrossPage keeps the list in the page-wide store.
func (list *ListValue[Item]) AcrossPage() *ListValue[Item] {
	list.acrossPage()
	return list
}

// SavedInBrowser saves the list in the browser under key, so it is
// kept between visits and shared by the site's tabs. The server writes the
// starting list; the page reads the saved one as it starts.
func (list *ListValue[Item]) SavedInBrowser(key StorageKey) *ListValue[Item] {
	list.saveInBrowser(key)
	return list
}

// Append adds item at the end of the list.
func (list *ListValue[Item]) Append(item Item) hyperscript.Command {
	return hyperscript.Call(list.Value().Method(hyperscript.MethodPush, hyperscript.Json(item)))
}

// Remove takes every item equal to item out of the list.
func (list *ListValue[Item]) Remove(item Item) hyperscript.Command {
	return list.removeEqualTo(hyperscript.Json(item))
}

// removeEqualTo takes every item equal to item, an object literal, out of
// the list. Items are compared as JSON text.
func (list *ListValue[Item]) removeEqualTo(item hyperscript.Expression) hyperscript.Command {
	written := hyperscript.JsonNamespace().Method(hyperscript.MethodStringify, item)
	return list.set(list.Value().Method(hyperscript.MethodFilter, hyperscript.Lambda(func(held hyperscript.Value) hyperscript.Expression {
		return hyperscript.JsonNamespace().Method(hyperscript.MethodStringify, held).NotEquals(written)
	})))
}

// Toggle takes item out of the list when the list includes it, and
// adds it at the end when it does not.
func (list *ListValue[Item]) Toggle(item Item) hyperscript.Command {
	return hyperscript.If(list.Includes(item), list.Remove(item)).Else(list.Append(item))
}

// Includes is true while the list holds an item equal to item.
func (list *ListValue[Item]) Includes(item Item) hyperscript.Expression {
	written := hyperscript.JsonNamespace().Method(hyperscript.MethodStringify, hyperscript.Json(item))
	return condition{
		Value: list.Value().Method(hyperscript.MethodSome, hyperscript.Lambda(func(held hyperscript.Value) hyperscript.Expression {
			return hyperscript.JsonNamespace().Method(hyperscript.MethodStringify, held).Equals(written)
		})),
		starting: list.startsWith(item),
	}
}

// Lacks is true while the list holds no item equal to item.
func (list *ListValue[Item]) Lacks(item Item) hyperscript.Expression {
	return condition{Value: hyperscript.Not(list.Includes(item).(condition).Value), starting: !list.startsWith(item)}
}

// startsWith is whether the starting items include one equal to item,
// compared as the page compares them, as JSON.
func (list *ListValue[Item]) startsWith(item Item) bool {
	wanted := hyperscript.Json(item).HyperscriptExpression()
	for _, held := range list.items {
		if hyperscript.Json(held).HyperscriptExpression() == wanted {
			return true
		}
	}
	return false
}

// Clear empties the list.
func (list *ListValue[Item]) Clear() hyperscript.Command { return list.set(hyperscript.Array()) }

// Count is how many items the list holds.
func (list *ListValue[Item]) Count() hyperscript.Expression {
	return count{Value: list.Value().Property(hyperscript.PropertyLength).Value, starting: len(list.items)}
}

func (list *ListValue[Item]) start() hyperscript.Command {
	if len(list.items) == 0 {
		return list.starting(hyperscript.Array())
	}
	return list.starting(hyperscript.Json(list.items))
}

func (list *ListValue[Item]) display() string { return "" }

// count is how many items a list holds, shown as its starting count
// before the page reads it.
type count struct {
	hyperscript.Value
	starting int
}

func (count count) display() string { return strconv.Itoa(count.starting) }
