package state

import (
	"strconv"

	"github.com/raitucarp/gomix/addons/hyperscript"
)

// NumberValue is a number kept on the page.
type NumberValue struct {
	place
	initial float64
}

// Number keeps a number on the page, starting at initial.
func Number(initial float64) *NumberValue {
	return &NumberValue{place: newPlace(), initial: initial}
}

// AcrossPage keeps the number in the page-wide store.
func (number *NumberValue) AcrossPage() *NumberValue {
	number.acrossPage()
	return number
}

// SavedInBrowser saves the number in the browser under key, so it is
// kept between visits and shared by the site's tabs. The server writes the
// starting number; the page reads the saved one as it starts.
func (number *NumberValue) SavedInBrowser(key StorageKey) *NumberValue {
	number.saveInBrowser(key)
	return number
}

// Add adds amount to the number.
func (number *NumberValue) Add(amount float64) hyperscript.Command {
	return hyperscript.Increment(number).By(hyperscript.Number(amount))
}

// Subtract takes amount from the number.
func (number *NumberValue) Subtract(amount float64) hyperscript.Command {
	return hyperscript.Decrement(number).By(hyperscript.Number(amount))
}

// Set gives the number a new value.
func (number *NumberValue) Set(to float64) hyperscript.Command {
	return number.set(hyperscript.Number(to))
}

// Reset gives the number its starting value again.
func (number *NumberValue) Reset() hyperscript.Command { return number.Set(number.initial) }

func (number *NumberValue) start() hyperscript.Command {
	return number.starting(hyperscript.Number(number.initial))
}

func (number *NumberValue) display() string {
	return strconv.FormatFloat(number.initial, 'f', -1, 64)
}
