package state

// OnChange makes changes each time what watched reads changes, such as
// saving a list as items are added.
func (reactions *Reactions) OnChange(watched Expression, changes ...Change) *Reactions {
	return reactions.block("when "+watched.expression()+" changes", changes)
}
