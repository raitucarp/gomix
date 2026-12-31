package state

import (
	"strconv"

	"github.com/raitucarp/gomix/addons/hyperscript"
)

// FlagValue is a yes or no kept on the page.
type FlagValue struct {
	place
	initial bool
}

// Flag keeps a yes or no on the page, starting at initial.
func Flag(initial bool) *FlagValue {
	return &FlagValue{place: newPlace(), initial: initial}
}

// AcrossPage keeps the flag in the page-wide store.
func (flag *FlagValue) AcrossPage() *FlagValue {
	flag.acrossPage()
	return flag
}

// SavedInBrowser saves the flag in the browser under key, so it is
// kept between visits and shared by the site's tabs. The server writes the
// starting flag; the page reads the saved one as it starts.
func (flag *FlagValue) SavedInBrowser(key StorageKey) *FlagValue {
	flag.saveInBrowser(key)
	return flag
}

// Toggle turns the flag over.
func (flag *FlagValue) Toggle() hyperscript.Command { return flag.set(hyperscript.Not(flag)) }

// Set gives the flag a new value.
func (flag *FlagValue) Set(to bool) hyperscript.Command {
	return flag.set(hyperscript.Boolean(to))
}

// Reset gives the flag its starting value again.
func (flag *FlagValue) Reset() hyperscript.Command { return flag.Set(flag.initial) }

// Chooses runs whenSet when the flag is set, and whenNotSet when it is
// not.
func (flag *FlagValue) Chooses(whenSet hyperscript.Command, whenNotSet hyperscript.Command) hyperscript.Command {
	return hyperscript.If(flag, whenSet).Else(whenNotSet)
}

func (flag *FlagValue) start() hyperscript.Command {
	return flag.starting(hyperscript.Boolean(flag.initial))
}

func (flag *FlagValue) display() string { return strconv.FormatBool(flag.initial) }
