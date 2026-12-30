package state

// Show shows target, taking away its hidden attribute.
func Show(target Target) Change {
	return Change{command: "remove @hidden from " + target.reference}
}

// Hide hides target with the hidden attribute.
func Hide(target Target) Change {
	return Change{command: "add @hidden to " + target.reference}
}
