package state

import (
	"strconv"
	"sync/atomic"
)

// declared counts the names given so far, so each is new.
var declared atomic.Int64

// generatedName gives a value, an event or an element a name of its own,
// so the page never depends on names typed in two places. kind starts the
// name, to say what it names in the page's source.
func generatedName(kind string) string {
	return "gomix" + kind + strconv.FormatInt(declared.Add(1), 10)
}
