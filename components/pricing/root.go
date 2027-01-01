package pricing

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a pricing section.
type RootComponent struct {
	plans      []*PlanComponent
	switchName string
	label      components.IsComponent
	options    []*PeriodOptionComponent
	built      *element.HtmlElement
}

// Root renders plans side by side, as many columns as fit, in the order
// given.
func Root(plans ...*PlanComponent) *RootComponent {
	return &RootComponent{plans: plans}
}

// Switch adds a choice of period above the plans: a group of radio
// buttons named name, unique on the page, and labelled label for
// assistive technology. The first option is chosen as the page loads,
// and each plan shows the price it has for the period chosen, given with
// PriceFor. A second Switch replaces the first.
func (pricing *RootComponent) Switch(name string, label components.IsComponent, options ...*PeriodOptionComponent) *RootComponent {
	pricing.switchName = name
	pricing.label = label
	pricing.options = options
	return pricing
}

// Element builds the pricing section once.
func (pricing *RootComponent) Element() *element.HtmlElement {
	if pricing.built != nil {
		return pricing.built
	}
	theElement := element.Div().Element()
	recipe.Part(theElement, ui.RootPart)
	if len(pricing.options) > 0 {
		group := element.FieldSet().Element()
		recipe.Part(group, partSwitch)
		legend := element.Legend(pricing.label.Element()).Element()
		recipe.Part(legend, partSwitchLabel)
		group.Children(legend)
		for index, option := range pricing.options {
			group.Children(option.render(pricing.switchName, index == 0))
		}
		theElement.Children(group)
	}
	list := element.Div().Element()
	recipe.Part(list, partPlans)
	for _, plan := range pricing.plans {
		list.Children(plan.Element())
	}
	theElement.Children(list)
	pricing.built = theElement
	return theElement
}

// Component returns the pricing section for utility styles.
func (pricing *RootComponent) Component() *components.Comp {
	return &components.Comp{El: pricing.Element()}
}
