// Package generatedname gives the names a page's scripts and styles declare
// for themselves: a class, an event, a variable, an element's id. Each is
// new, so a page never depends on a name typed in two places.
//
// A name is declared as a placeholder that nothing else writes, and the
// page that renders it gives it its number: the first name on the page is
// 1, the next 2, in the order they come in the page, after letters of the
// page's address. Pages render at once, on a server and in a static build,
// so a number from one counter for the whole program would depend on the
// order pages happen to render in, and a page would read differently from
// build to build.
package generatedname

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"sync/atomic"
)

// digits is how many digits a placeholder writes its number in: enough for
// any number the counter reaches, so every placeholder is as long as any
// other, and placeholders sort in the order they were declared.
const digits = 19

// marker comes between a name and its number in a placeholder. It is made
// of lower-case letters and digits, so it is read whole in a script, a
// selector, an id, an attribute's name and a custom element's name, and it
// survives a name put in lower case. It is worked out rather than written,
// so no source file, nor a page showing one, holds it.
var marker = func() string {
	sum := sha256.Sum256([]byte("gomix generated name"))
	return "zq" + hex.EncodeToString(sum[:])[:10]
}()

// declared counts the names declared so far, so each is new.
var declared atomic.Int64

// New declares a name that starts with gomix and kind, for what it names
// in the page's source, and ends with the number the page gives it.
func New(kind string) string {
	return "gomix" + kind + Number()
}

// Number declares a name of its own and returns the part the page writes
// as its number, for a name made some other way, such as a custom
// element's, which needs a hyphen.
func Number() string {
	return placeholder(declared.Add(1))
}

// placeholder is what a name declared with number holds until a page
// numbers it: the marker, then number in all its digits.
func placeholder(number int64) string {
	written := make([]byte, 0, len(marker)+digits)
	written = append(written, marker...)
	digitsOf := strconv.AppendInt(nil, number, 10)
	for range digits - len(digitsOf) {
		written = append(written, '0')
	}
	return string(append(written, digitsOf...))
}

// Contains reports whether text holds a name still waiting for its number.
func Contains(text string) bool {
	return strings.Contains(text, marker)
}
