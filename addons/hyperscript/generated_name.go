package hyperscript

import "github.com/raitucarp/gomix/internal/generatedname"

// Each page numbers the names it renders, in the order they come in it,
// so a page reads the same whatever order pages render in, or whatever
// renders at the same time; a name holds a placeholder for its number
// until then. Names declared before a page renders, in package variables,
// keep one number in every page.

// GeneratedName gives a variable, an event, a function or an element a
// name of its own, so a page never depends on a name typed in two places.
// kind starts the name, to say what it names in the page's source.
func GeneratedName(kind string) string {
	return generatedname.New(kind)
}
