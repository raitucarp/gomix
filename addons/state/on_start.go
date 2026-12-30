package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// OnStart runs commands once, as the component starts.
func (reactions *Reactions) OnStart(commands ...hyperscript.Command) *Reactions {
	return reactions.block(func(commands ...hyperscript.Command) hyperscript.Feature {
		return hyperscript.Init(commands...)
	}, commands)
}
