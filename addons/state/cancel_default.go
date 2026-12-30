package state

// CancelDefault keeps the browser from doing what the event would do,
// such as sending a form or following a link.
func CancelDefault() Change {
	return Change{command: "halt the event's default"}
}
