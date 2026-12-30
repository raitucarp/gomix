package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// On makes changes each time event happens on the component.
func (reactions *Reactions) On(event hyperscript.HtmlEvent, changes ...Change) *Reactions {
	return reactions.block("on "+string(event), changes)
}

// OnClick makes changes each time the component is clicked.
func (reactions *Reactions) OnClick(changes ...Change) *Reactions {
	return reactions.On(hyperscript.EventClick, changes...)
}

// OnInput makes changes each time the reader types into the component.
func (reactions *Reactions) OnInput(changes ...Change) *Reactions {
	return reactions.On(hyperscript.EventInput, changes...)
}

// OnSubmit makes changes each time the component, a form, is submitted.
// Add CancelDefault to keep the browser from sending the form.
func (reactions *Reactions) OnSubmit(changes ...Change) *Reactions {
	return reactions.On(hyperscript.EventSubmit, changes...)
}
