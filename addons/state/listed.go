package state

import (
	"fmt"
	"reflect"

	"github.com/raitucarp/gomix/addons/hyperscript"
)

// Listed is an item of a list as Each's build function sees it. Build is
// called for each starting item, which the server writes, and once more
// for the template the page fills as the list changes, so the item's
// look is written once. Read the item's fields through Listed, never
// from a Go variable, so both agree.
type Listed[Item any] struct {
	list *ListValue[Item]
	// item is the item, when the server writes it.
	item *Item
	// read is the item in the template, when the page writes it.
	read hyperscript.Value
}

// Text is a field of the item as text, for Text or an attribute.
func (listed Listed[Item]) Text(field func(item *Item) any) string {
	if listed.item != nil {
		return fmt.Sprint(fieldOf(listed.item, field))
	}
	return hyperscript.Interpolate(listed.read.Property(hyperscript.FieldName(field)))
}

// Value is a field of the item as a hyperscript value, for the commands
// of a reaction inside the item.
func (listed Listed[Item]) Value(field func(item *Item) any) hyperscript.Expression {
	if listed.item != nil {
		return hyperscript.Json(fieldOf(listed.item, field))
	}
	return literal(listed.read.Property(hyperscript.FieldName(field)).Value)
}

// Remove takes the item, and every item equal to it, out of the list.
func (listed Listed[Item]) Remove() hyperscript.Command {
	if listed.item != nil {
		return listed.list.Remove(*listed.item)
	}
	return listed.list.removeEqualTo(literal(listed.read))
}

// literal is read, written into the template's markup as a hyperscript
// literal as the page fills it: the item's own value, not a name that
// means nothing once the template is filled.
type literal hyperscript.Value

func (written literal) HyperscriptExpression() string {
	return hyperscript.Interpolate(hyperscript.Value(written).As(hyperscript.ConversionJsonString))
}

// fieldOf is the value of field in item.
func fieldOf[Item any](item *Item, field func(item *Item) any) any {
	return reflect.ValueOf(field(item)).Elem().Interface()
}
