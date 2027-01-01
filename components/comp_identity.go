package components

import "github.com/raitucarp/gomix/element"

// Id gives the component's element an id, so other parts of the page can
// point at it: a popover's target, a tour step, a portal's container or a
// link to a section, as in Box(...).Component().Id("portal-target").
func (c *Comp) Id(identifier element.ElementIdentifier) *Comp {
	c.El.Id(identifier)
	return c
}
