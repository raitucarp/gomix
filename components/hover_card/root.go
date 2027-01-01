package hover_card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"time"
)

// RootComponent is a hover card: its link and its card.
type RootComponent struct {
	element    *element.HtmlElement
	identifier string
	trigger    *TriggerComponent
	content    *ContentComponent
	interest   behavior.InterestOptions
}

// Root renders a hover card. identifier is the id of the card and must be
// unique on the page. parts are the trigger and the content; the card
// shows below the link.
func Root(identifier string, parts ...components.IsComponent) *RootComponent {
	hoverCard := &RootComponent{
		element:    element.Span().Element(),
		identifier: identifier,
		interest:   behavior.InterestOptions{OpenDelay: 600 * time.Millisecond, CloseDelay: 300 * time.Millisecond, Native: true},
	}
	recipe.Part(hoverCard.element, ui.RootPart)
	for _, part := range parts {
		switch part := part.(type) {
		case *TriggerComponent:
			hoverCard.trigger = part
		case *ContentComponent:
			hoverCard.content = part
		}
		hoverCard.element.Children(part.Element())
	}
	if hoverCard.trigger != nil && hoverCard.content != nil {
		hoverCard.content.element.Id(element.ElementIdentifier(identifier))
		hoverCard.trigger.element.AriaDetails(element.ElementIdentifier(identifier))
		hoverCard.applyInterest()
	}
	return hoverCard.Placement(ui.PlacementBottom)
}

// applyInterest shows the card on interest in the link, with the current
// options.
func (hoverCard *RootComponent) applyInterest() {
	if hoverCard.trigger != nil {
		behavior.Interest(hoverCard.trigger.element, element.ElementIdentifier(hoverCard.identifier), hoverCard.interest)
	}
}

// Placement sets where the card sits next to the link. It moves to the
// opposite side when there is no room.
func (hoverCard *RootComponent) Placement(placement behavior.Placement) *RootComponent {
	if hoverCard.trigger != nil && hoverCard.content != nil {
		positioner := hoverCard.content.element
		positioner.RemoveAttribute("data-style-default")
		positioner.RemoveAttribute("data-classname")
		behavior.Anchor(hoverCard.trigger.element, positioner, element.ElementIdentifier(hoverCard.identifier+"-trigger"), placement)
	}
	return hoverCard
}

// OpenDelay sets how long the pointer rests on the link before the card
// shows; 600ms by default.
func (hoverCard *RootComponent) OpenDelay(delay time.Duration) *RootComponent {
	hoverCard.interest.OpenDelay = delay
	hoverCard.applyInterest()
	return hoverCard
}

// CloseDelay sets how long the card stays after the pointer leaves the
// link and the card; 300ms by default.
func (hoverCard *RootComponent) CloseDelay(delay time.Duration) *RootComponent {
	hoverCard.interest.CloseDelay = delay
	hoverCard.applyInterest()
	return hoverCard
}

// Disabled keeps the card from showing; the link still works.
func (hoverCard *RootComponent) Disabled() *RootComponent {
	hoverCard.interest.Disabled = true
	if hoverCard.trigger != nil {
		hoverCard.trigger.element.RemoveAttribute("interestfor")
	}
	hoverCard.applyInterest()
	return hoverCard
}

// Size sets how wide the card is.
func (hoverCard *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(hoverCard.element, ui.KeySize, string(size))
	return hoverCard
}

// Palette sets the colours of the link.
func (hoverCard *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(hoverCard.element, palette)
	return hoverCard
}

// Element returns the hover card's element.
func (hoverCard *RootComponent) Element() *element.HtmlElement { return hoverCard.element }

// Component returns the hover card for utility styles.
func (hoverCard *RootComponent) Component() *components.Comp {
	return &components.Comp{El: hoverCard.element}
}
