package htmx

// Selector picks elements for an attribute such as hx-target or
// hx-indicator: a CSS selector, or one of htmx's relative selectors.
type Selector string

// The relative selectors that need no CSS selector.
const (
	// This is the element itself.
	This Selector = "this"
	// Next is the element's next sibling.
	Next Selector = "next"
	// Previous is the element's previous sibling.
	Previous Selector = "previous"
)

// Closest is the nearest ancestor, or the element itself, matching css.
func Closest(css string) Selector { return Selector("closest " + css) }

// Find is the first descendant matching css.
func Find(css string) Selector { return Selector("find " + css) }

// NextMatching is the first element after this one matching css.
func NextMatching(css string) Selector { return Selector("next " + css) }

// PreviousMatching is the first element before this one matching css.
func PreviousMatching(css string) Selector { return Selector("previous " + css) }
