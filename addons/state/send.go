package state

// Send fires event on target, for the reactions and scripts that wait for
// it.
func Send(event *PageEvent, target Target) Change {
	return Change{command: "send " + event.Name() + " to " + target.reference}
}
