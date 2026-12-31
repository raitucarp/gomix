package state

import (
	"fmt"

	"github.com/raitucarp/gomix/addons/hyperscript"
)

// ChoiceValue is one of a set of options kept on the page, such as the
// status of an order. Options are a Go type, usually constants, so only
// an option of that type can be chosen or matched.
type ChoiceValue[Option comparable] struct {
	place
	initial Option
	// unsetAtStart, when given, says the choice starts with no option, as
	// a machine nested in a state the page does not start in.
	unsetAtStart func() bool
}

// Choice keeps one of a set of options on the page, starting at initial.
func Choice[Option comparable](initial Option) *ChoiceValue[Option] {
	return &ChoiceValue[Option]{place: newPlace(), initial: initial}
}

// AcrossPage keeps the choice in the page-wide store.
func (choice *ChoiceValue[Option]) AcrossPage() *ChoiceValue[Option] {
	choice.acrossPage()
	return choice
}

// SavedInBrowser saves the choice in the browser under key, so it is
// kept between visits and shared by the site's tabs. The server writes the
// starting choice; the page reads the saved one as it starts.
func (choice *ChoiceValue[Option]) SavedInBrowser(key StorageKey) *ChoiceValue[Option] {
	choice.saveInBrowser(key)
	return choice
}

// Set chooses option.
func (choice *ChoiceValue[Option]) Set(option Option) hyperscript.Command {
	return choice.set(hyperscript.Json(option))
}

// Reset chooses the starting option again.
func (choice *ChoiceValue[Option]) Reset() hyperscript.Command { return choice.Set(choice.initial) }

// Is is true while option is chosen.
func (choice *ChoiceValue[Option]) Is(option Option) hyperscript.Expression {
	return condition{Value: choice.Value().Equals(hyperscript.Json(option)), starting: choice.startsAt(option)}
}

// IsOneOf is true while any of options is chosen, such as the states in
// which a notice is shown.
func (choice *ChoiceValue[Option]) IsOneOf(options ...Option) hyperscript.Expression {
	var test hyperscript.Value
	starting := false
	for index, option := range options {
		equals := choice.Value().Equals(hyperscript.Json(option))
		if index == 0 {
			test = equals
		} else {
			test = test.Or(equals)
		}
		starting = starting || choice.startsAt(option)
	}
	return condition{Value: test, starting: starting}
}

// startsUnset is whether the choice starts with no option.
func (choice *ChoiceValue[Option]) startsUnset() bool {
	return choice.unsetAtStart != nil && choice.unsetAtStart()
}

// startsAt is whether option is chosen as the page starts.
func (choice *ChoiceValue[Option]) startsAt(option Option) bool {
	return !choice.startsUnset() && option == choice.initial
}

// unset takes away the chosen option, so no option is chosen.
func (choice *ChoiceValue[Option]) unset() hyperscript.Command {
	return choice.set(hyperscript.Json(""))
}

func (choice *ChoiceValue[Option]) start() hyperscript.Command {
	if choice.startsUnset() {
		return choice.starting(hyperscript.Json(""))
	}
	return choice.starting(hyperscript.Json(choice.initial))
}

func (choice *ChoiceValue[Option]) display() string {
	if choice.startsUnset() {
		return ""
	}
	return fmt.Sprint(choice.initial)
}
