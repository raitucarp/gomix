package state

import (
	"fmt"
	"regexp"
)

// identifier is what a value's name may be: a name hyperscript reads as a
// variable.
var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// checkName stops the program with the reason when name cannot name a
// value, as a value is declared, before a page is served.
func checkName(name string) {
	if !identifier.MatchString(name) {
		panic(fmt.Sprintf("gomix: state value %q: a name is letters, digits and underscores, not starting with a digit", name))
	}
}
