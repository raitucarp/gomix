package state

// Focus moves the keyboard's focus to target.
func Focus(target Target) Change {
	return Change{command: "call " + target.reference + ".focus()"}
}
