package hyperscript

import (
	"strconv"
	"sync/atomic"
)

// declared counts the names given so far, so each is new.
var declared atomic.Int64

// GeneratedName gives a variable, an event, a function or an element a
// name of its own, so a page never depends on a name typed in two places.
// kind starts the name, to say what it names in the page's source.
func GeneratedName(kind string) string {
	return "gomix" + kind + strconv.FormatInt(declared.Add(1), 10)
}
