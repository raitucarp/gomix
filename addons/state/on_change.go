package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// OnChange runs commands whenever watched changes, with hyperscript.It as
// its new value.
func (reactions *Reactions) OnChange(watched hyperscript.Expression, commands ...hyperscript.Command) *Reactions {
	return reactions.block(func(commands ...hyperscript.Command) hyperscript.Feature {
		return hyperscript.When(watched, commands...)
	}, commands)
}
