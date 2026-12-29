package layout

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/value"
)

type aspectRatio struct {
	component *components.Comp
}

func AspectRatio(children ...components.IsComponent) *aspectRatio {
	c := &aspectRatio{
		component: &components.Comp{
			El: element.Div().Element(),
		},
	}

	c.component.Children(children...)

	return c
}

func (a *aspectRatio) Ratio(antecedent, consequent int) *aspectRatio {
	a.component.Aspect(value.Fraction(value.Number(antecedent), value.Number(consequent)))
	return a
}

func (a *aspectRatio) Children(children ...components.IsComponent) *aspectRatio {
	a.component.Children(children...)
	return a
}

func (a *aspectRatio) Element() *element.HtmlElement {
	return a.component.El
}

func (a *aspectRatio) Component() *components.Comp {
	return a.component
}
