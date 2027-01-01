package pricing

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// PlanComponent is one plan of a pricing section.
type PlanComponent struct {
	name        components.IsComponent
	badge       components.IsComponent
	description []components.IsComponent
	prices      []*element.HtmlElement
	features    []components.IsComponent
	action      components.IsComponent
	built       *element.HtmlElement
}

// Plan renders a plan named name, a third-level heading. Its parts are
// written in a fixed order whatever the order of the calls: the name and
// badge, the description, the prices, the features and the action.
func Plan(name components.IsComponent) *PlanComponent {
	return &PlanComponent{name: name}
}

// Description says who the plan is for, in a sentence.
func (plan *PlanComponent) Description(children ...components.IsComponent) *PlanComponent {
	plan.description = children
	return plan
}

// Price is what the plan costs whatever the period: an amount, such as
// "€6" or "Free", and a unit, such as "a month" or "for ever".
func (plan *PlanComponent) Price(amount components.IsComponent, unit components.IsComponent) *PlanComponent {
	plan.prices = append(plan.prices, price(amount, unit))
	return plan
}

// PriceFor is what the plan costs for one period of the switch; the plan
// shows it while that period is chosen. Give one for each option of the
// switch.
func (plan *PlanComponent) PriceFor(period Period, amount components.IsComponent, unit components.IsComponent) *PlanComponent {
	written := price(amount, unit)
	written.AddAttribute(periodAttribute, string(period))
	plan.prices = append(plan.prices, written)
	return plan
}

// Features lists what the plan includes, each with a check mark that
// assistive technology skips.
func (plan *PlanComponent) Features(features ...components.IsComponent) *PlanComponent {
	plan.features = append(plan.features, features...)
	return plan
}

// Action is what a visitor does to choose the plan, such as a button or a
// link to sign up.
func (plan *PlanComponent) Action(component components.IsComponent) *PlanComponent {
	plan.action = component
	return plan
}

// Highlighted marks the plan most visitors should choose: its border takes
// the palette's colour and label, such as "Most popular", shows beside
// its name.
func (plan *PlanComponent) Highlighted(label components.IsComponent) *PlanComponent {
	plan.badge = label
	return plan
}

// Element builds the plan once.
func (plan *PlanComponent) Element() *element.HtmlElement {
	if plan.built != nil {
		return plan.built
	}
	theElement := element.Div().Element()
	recipe.Part(theElement, partPlan)
	heading := element.H3(plan.name.Element()).Element()
	recipe.Part(heading, partPlanName)
	header := element.Div(heading).Element()
	recipe.Part(header, partPlanHeader)
	if plan.badge != nil {
		badge := element.Span(plan.badge.Element()).Element()
		recipe.Part(badge, partBadge)
		header.Children(badge)
		theElement.AddAttributeBool(highlightedAttribute)
	}
	theElement.Children(header)
	if len(plan.description) > 0 {
		theElement.Children(part(element.P().Element(), partDescription, plan.description))
	}
	for _, price := range plan.prices {
		theElement.Children(price)
	}
	if len(plan.features) > 0 {
		theElement.Children(plan.featureList())
	}
	if plan.action != nil {
		theElement.Children(part(element.Div().Element(), partAction, []components.IsComponent{plan.action}))
	}
	plan.built = theElement
	return theElement
}

// featureList lists the features, each after a check mark.
func (plan *PlanComponent) featureList() *element.HtmlElement {
	list := element.Ul().Element()
	recipe.Part(list, partFeatures)
	for _, feature := range plan.features {
		check := ui.RenderGlyph(ui.GlyphCheck)
		check.AddAttribute("aria-hidden", "true")
		recipe.Part(check, partCheck)
		item := element.Li(check, feature.Element()).Element()
		recipe.Part(item, partFeature)
		list.Children(item)
	}
	return list
}

// price writes an amount and its unit.
func price(amount components.IsComponent, unit components.IsComponent) *element.HtmlElement {
	written := part(element.Span().Element(), partAmount, []components.IsComponent{amount})
	per := part(element.Span().Element(), partUnit, []components.IsComponent{unit})
	theElement := element.P(written, per).Element()
	recipe.Part(theElement, partPrice)
	return theElement
}

// part renders children inside element, marked as name.
func part(theElement *element.HtmlElement, name string, children []components.IsComponent) *element.HtmlElement {
	recipe.Part(theElement, name)
	for _, child := range children {
		theElement.Children(child.Element())
	}
	return theElement
}
