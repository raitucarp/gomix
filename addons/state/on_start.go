package state

// OnStart makes changes once, as the component starts.
func (reactions *Reactions) OnStart(changes ...Change) *Reactions {
	return reactions.block("init", changes)
}
