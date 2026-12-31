package state

import (
	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/element"
)

// Shows keeps the component's text equal to shown, a value or any
// expression that reads one. An empty component starts with the value's
// starting text, so the page reads well before hyperscript starts.
func (reactions *Reactions) Shows(shown hyperscript.Expression) *Reactions {
	node := reactions.Element().GetNode()
	if starting, hasStart := shown.(displayed); hasStart && node.FirstChild == nil {
		reactions.Element().Children(element.Text(starting.display()))
	}
	return reactions.Follows(hyperscript.Set(hyperscript.Me().Property(hyperscript.PropertyTextContent), shown))
}
