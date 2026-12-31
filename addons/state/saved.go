package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// StorageKey names a value saved in the browser. Declare it once, as a
// constant, and give it a new name when the kind of value saved under it
// changes, so a page never reads a saved value of another kind:
//
//	const cartKey StorageKey = "cart"
type StorageKey string

// saveInBrowser saves the value in the browser's local storage under key.
func (value *place) saveInBrowser(key StorageKey) {
	value.saved = key
}

// key is the value's storage key, as hyperscript text.
func (value *place) key() hyperscript.Value {
	return hyperscript.Words(string(value.saved))
}

// stored is the text the browser keeps for the value, or null.
func (value *place) stored() hyperscript.Value {
	return hyperscript.LocalStorage().Method(hyperscript.MethodGetItem, value.key())
}

// fromStorage starts a saved value from what the browser keeps, and from
// initial when it keeps nothing.
func (value *place) fromStorage(initial hyperscript.Command) hyperscript.Command {
	return hyperscript.If(value.stored().NotEquals(hyperscript.Null()),
		value.set(hyperscript.JsonNamespace().Method(hyperscript.MethodParse, value.stored())),
	).Else(initial)
}

// saving keeps the browser's copy of a saved value in step: every change
// is written to it, and a change another tab writes is read back. The
// value is watched as JSON text, so an item pushed onto a list counts as a
// change too.
func (value *place) saving() []hyperscript.Feature {
	if value.saved == "" {
		return nil
	}
	written := hyperscript.JsonNamespace().Method(hyperscript.MethodStringify, value.variable)
	write := hyperscript.When(written,
		hyperscript.Call(hyperscript.LocalStorage().Method(hyperscript.MethodSetItem, value.key(), hyperscript.It())),
	)
	event := hyperscript.CurrentEvent()
	changed := event.Property(hyperscript.PropertyNewValue).Value
	follow := hyperscript.On(hyperscript.Listen(hyperscript.EventStorage).From(hyperscript.Window()),
		hyperscript.If(event.Property(hyperscript.PropertyKey).Value.Equals(value.key()).And(changed.NotEquals(hyperscript.Null())),
			value.set(hyperscript.JsonNamespace().Method(hyperscript.MethodParse, changed)),
		),
	)
	return []hyperscript.Feature{write, follow}
}

// saver is a value that may be saved in the browser.
type saver interface {
	saving() []hyperscript.Feature
}
