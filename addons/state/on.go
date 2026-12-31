package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// On runs commands each time handler's event happens: an event of the
// browser such as hyperscript.EventKeyDown, one of your own from
// hyperscript.NewEvent, or a hyperscript.Listen with its options.
func (reactions *Reactions) On(handler hyperscript.Handler, commands ...hyperscript.Command) *Reactions {
	return reactions.block(func(commands ...hyperscript.Command) hyperscript.Feature {
		return hyperscript.On(handler, commands...)
	}, commands)
}

// OnClick runs commands each time the component is clicked.
func (reactions *Reactions) OnClick(commands ...hyperscript.Command) *Reactions {
	return reactions.On(hyperscript.EventClick, commands...)
}

// OnInput runs commands each time the reader changes the component's
// value.
func (reactions *Reactions) OnInput(commands ...hyperscript.Command) *Reactions {
	return reactions.On(hyperscript.EventInput, commands...)
}

// OnSubmit runs commands each time the component, a form, is sent.
func (reactions *Reactions) OnSubmit(commands ...hyperscript.Command) *Reactions {
	return reactions.On(hyperscript.EventSubmit, commands...)
}
