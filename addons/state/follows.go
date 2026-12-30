package state

// Follows makes changes as the component starts, and again whenever a
// value they read changes, with no need to say which.
func (reactions *Reactions) Follows(changes ...Change) *Reactions {
	return reactions.block("live", changes)
}
