package state

import (
	"fmt"
	"regexp"
)

// attributeName is what an attribute's name may be.
var attributeName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.:-]*$`)

// SetAttribute sets target's attribute name to what value reads, such as
// aria-expanded to whether a panel is open.
func SetAttribute(target Target, name string, value Expression) Change {
	if !attributeName.MatchString(name) {
		panic(fmt.Sprintf("gomix: state attribute %q: not an attribute name", name))
	}
	return Change{command: "set @" + name + " of " + target.reference + " to " + value.expression()}
}
