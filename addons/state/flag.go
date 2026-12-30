package state

import "strconv"

// FlagValue is a yes or no a component holds, such as whether a panel is
// open.
type FlagValue struct {
	place
	initial bool
}

// Flag declares a flag called name, starting as initial.
func Flag(name string, initial bool) *FlagValue {
	return &FlagValue{place: newPlace(name), initial: initial}
}

// AcrossPage puts the flag in the page-wide store.
func (flag *FlagValue) AcrossPage() *FlagValue {
	flag.pageWide = true
	return flag
}

// Toggle turns the flag over.
func (flag *FlagValue) Toggle() Change { return flag.set("not " + flag.expression()) }

// Set makes the flag to.
func (flag *FlagValue) Set(to bool) Change { return flag.set(strconv.FormatBool(to)) }

// Reset brings the flag back to how it started.
func (flag *FlagValue) Reset() Change { return flag.Set(flag.initial) }

// Chooses makes one change while the flag is set and another while it is
// not, such as showing or hiding a panel.
func (flag *FlagValue) Chooses(whenSet Change, whenNotSet Change) Change {
	return Change{command: "if " + flag.expression() + " " + whenSet.command + " else " + whenNotSet.command + " end"}
}

func (flag *FlagValue) start() string   { return flag.starting(strconv.FormatBool(flag.initial)) }
func (flag *FlagValue) display() string { return strconv.FormatBool(flag.initial) }
