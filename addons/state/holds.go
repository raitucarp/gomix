package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// Holds gives the component values: they start as the component starts,
// and everything inside it shares them. A page-wide value keeps what the
// store holds already. A value saved in the browser starts from what the
// browser keeps, and the component writes each change back.
func (reactions *Reactions) Holds(values ...Value) *Reactions {
	commands := make([]hyperscript.Command, len(values))
	for index, value := range values {
		commands[index] = value.start()
	}
	reactions.block(func(commands ...hyperscript.Command) hyperscript.Feature {
		return hyperscript.Init(commands...)
	}, commands)
	for _, value := range values {
		if saved, ok := value.(saver); ok {
			reactions.script.Features(saved.saving()...)
		}
	}
	return reactions
}
