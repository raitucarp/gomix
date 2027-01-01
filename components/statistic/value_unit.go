package statistic

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ValueUnitComponent is the unit after a statistic's value, such as "ms" or
// "kg", set smaller than the value.
type ValueUnitComponent struct {
	element *element.HtmlElement
}

// ValueUnit renders the unit after a statistic's value. Put it in ValueText.
func ValueUnit(children ...components.IsComponent) *ValueUnitComponent {
	element := element.Span().Element()
	recipe.Part(element, partValueUnit)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ValueUnitComponent{element: element}
}

// Element returns the unit's element.
func (unit *ValueUnitComponent) Element() *element.HtmlElement { return unit.element }
