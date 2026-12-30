package state

import (
	"fmt"
	"regexp"
)

// eventName is what the name of an event sent may be, such as
// cart:changed.
var eventName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_:.-]*$`)

// Send fires the event called event on target, for scripts and reactions
// that listen for it.
func Send(event string, target Target) Change {
	if !eventName.MatchString(event) {
		panic(fmt.Sprintf("gomix: state event %q: not an event name", event))
	}
	return Change{command: "send " + event + " to " + target.reference}
}
