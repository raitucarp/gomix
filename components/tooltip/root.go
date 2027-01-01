package tooltip

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/popover"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"time"
)

// RootComponent is a tooltip: its trigger and its label.
type RootComponent struct {
	element    *element.HtmlElement
	identifier string
	trigger    *TriggerComponent
	content    *ContentComponent
	interest   behavior.InterestOptions
	arrow      bool
}

// Root renders a tooltip. identifier is the id of the label and must be
// unique on the page. parts are the trigger and the content; the label
// shows above the trigger.
func Root(identifier string, parts ...components.IsComponent) *RootComponent {
	tooltip := &RootComponent{element: element.Div().Element(), identifier: identifier}
	recipe.Part(tooltip.element, ui.RootPart)
	for _, part := range parts {
		switch part := part.(type) {
		case *TriggerComponent:
			tooltip.trigger = part
		case *ContentComponent:
			tooltip.content = part
		}
		tooltip.element.Children(part.Element())
	}
	if tooltip.trigger != nil && tooltip.content != nil {
		tooltip.content.element.Id(element.ElementIdentifier(identifier))
		tooltip.trigger.element.AriaDescribedBy(element.ElementIdentifier(identifier))
		tooltip.applyInterest()
	}
	return tooltip.Placement(ui.PlacementTop)
}

// applyInterest shows the label on interest in the trigger, with the
// current options.
func (tooltip *RootComponent) applyInterest() {
	if tooltip.trigger != nil {
		behavior.Interest(tooltip.trigger.element, element.ElementIdentifier(tooltip.identifier), tooltip.interest)
	}
}

// Placement sets where the label sits next to the trigger. It moves to
// the opposite side when there is no room.
func (tooltip *RootComponent) Placement(placement behavior.Placement) *RootComponent {
	if tooltip.trigger != nil && tooltip.content != nil {
		positioner := tooltip.content.element
		positioner.RemoveAttribute("data-style-default")
		positioner.RemoveAttribute("data-classname")
		behavior.Anchor(tooltip.trigger.element, positioner, element.ElementIdentifier(tooltip.identifier+"-trigger"), placement)
	}
	return tooltip
}

// OpenDelay sets how long the pointer rests on the trigger before the
// label shows; 400ms by default. Focus shows it at once.
func (tooltip *RootComponent) OpenDelay(delay time.Duration) *RootComponent {
	tooltip.interest.OpenDelay = delay
	tooltip.applyInterest()
	return tooltip
}

// CloseDelay sets how long the label stays after the pointer leaves;
// 150ms by default.
func (tooltip *RootComponent) CloseDelay(delay time.Duration) *RootComponent {
	tooltip.interest.CloseDelay = delay
	tooltip.applyInterest()
	return tooltip
}

// ShowArrow points the label at the trigger with an arrow.
func (tooltip *RootComponent) ShowArrow() *RootComponent {
	if !tooltip.arrow && tooltip.content != nil {
		tooltip.arrow = true
		arrow := popover.Arrow().Element()
		panel := tooltip.content.panel.GetNode()
		panel.InsertBefore(arrow.GetNode(), panel.FirstChild)
	}
	return tooltip
}

// Disabled keeps the label from showing.
func (tooltip *RootComponent) Disabled() *RootComponent {
	tooltip.interest.Disabled = true
	tooltip.applyInterest()
	return tooltip
}

// Element returns the tooltip's element.
func (tooltip *RootComponent) Element() *element.HtmlElement { return tooltip.element }

// Component returns the tooltip for utility styles.
func (tooltip *RootComponent) Component() *components.Comp {
	return &components.Comp{El: tooltip.element}
}
