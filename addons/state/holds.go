package state

// Holds gives the component values, set to their starting values as it
// starts. A value the component holds is shared by everything inside it.
func (reactions *Reactions) Holds(values ...Value) *Reactions {
	changes := make([]Change, len(values))
	for index, value := range values {
		changes[index] = Change{command: value.start()}
	}
	return reactions.block("init", changes)
}
