package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// ShowsWhen shows the component while test is true and hides it while it
// is false, with the hidden attribute. Hiding keeps the element, so
// focus, scroll and typed text survive, and a hidden part is left out of
// what screen readers read. It is the advised way to show and hide;
// RendersWhen removes the content instead.
//
// The server writes the component hidden when it knows test starts false:
// a flag, its Not, a choice's Is or a list's IsEmpty.
func (reactions *Reactions) ShowsWhen(test hyperscript.Expression) *Reactions {
	if startsFalse(test) {
		reactions.Element().AddAttributeBool(attributeHidden)
	}
	return reactions.Follows(hyperscript.Show(hyperscript.Me()).With(hyperscript.VisibilityHidden).When(test))
}

// attributeHidden is the attribute VisibilityHidden sets.
const attributeHidden = string(hyperscript.AttributeHidden)
