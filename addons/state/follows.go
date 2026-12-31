package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// Follows runs commands now, and again whenever a value they read
// changes.
func (reactions *Reactions) Follows(commands ...hyperscript.Command) *Reactions {
	return reactions.block(func(commands ...hyperscript.Command) hyperscript.Feature {
		return hyperscript.Live(commands...)
	}, commands)
}
