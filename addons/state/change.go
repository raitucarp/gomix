package state

// Change is something a reaction does: change a value, or act on an
// element. Values and the commands of this package make them.
type Change struct {
	command string
}

// String is the hyperscript the change compiles to.
func (change Change) String() string { return change.command }
