package state

import "github.com/raitucarp/gomix/element"

// Shows keeps the component's text equal to what it reads. An empty
// component is written with the starting text, so the page shows it
// before any script runs.
func (reactions *Reactions) Shows(shown Expression) *Reactions {
	if reactions.element.GetNode().FirstChild == nil {
		reactions.element.Children(element.Text(shown.display()))
	}
	return reactions.feature("live set my textContent to " + shown.expression() + " end")
}
