package forms

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

type switchControl struct {
	component *components.Comp
}

func (c *switchControl) Component() *components.Comp {
	return c.component
}

func (c *switchControl) Element() *element.HtmlElement {
	return c.component.El
}

func Switch() *switchControl {
	c := &switchControl{
		component: &components.Comp{
			El: element.Input().Element(),
		},
	}

	c.component.El.AddAttribute("type", "checkbox")
	c.component.El.AddAttribute("role", "switch")

	c.component.El.AddAttribute("data-gomix-component", "Switch")
	c.component.El.AddAttribute("class", "chakra-switch")

	return c
}
