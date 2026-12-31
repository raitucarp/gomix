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

// Set chooses option.
func (choice *ChoiceValue[Option]) Set(option Option) hyperscript.Command {
	return choice.set(hyperscript.Json(option))
}

// Reset chooses the starting option again.
func (choice *ChoiceValue[Option]) Reset() hyperscript.Command { return choice.Set(choice.initial) }

// Is is true while option is chosen.
func (choice *ChoiceValue[Option]) Is(option Option) hyperscript.Expression {
	return condition{Value: choice.Value().Equals(hyperscript.Json(option)), starting: option == choice.initial}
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
		starting = starting || option == choice.initial
	}
	return condition{Value: test, starting: starting}
}

func (choice *ChoiceValue[Option]) start() hyperscript.Command {
	return choice.starting(hyperscript.Json(choice.initial))
}

func (choice *ChoiceValue[Option]) display() string { return fmt.Sprint(choice.initial) }
