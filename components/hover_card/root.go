package hover_card

import "time"

// RootComponent is a hover card: its link and its card.
type RootComponent struct {
	element    *HtmlElement
	identifier string
	trigger    *TriggerComponent
	content    *ContentComponent
	interest   InterestOptions
}

// Root renders a hover card. identifier is the id of the card and must be
// unique on the page. parts are the trigger and the content; the card
// shows below the link.
func Root(identifier string, parts ...IsComponent) *RootComponent {
	hoverCard := &RootComponent{
		element:    Span().Element(),
		identifier: identifier,
		interest:   InterestOptions{OpenDelay: 600 * time.Millisecond, CloseDelay: 300 * time.Millisecond, Native: true},
	}
	recipe.Part(hoverCard.element, RootPart)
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
		hoverCard.content.element.Id(identifier)
		hoverCard.trigger.element.Aria("details", identifier)
		hoverCard.applyInterest()
	}
	return hoverCard.Placement(PlacementBottom)
}

// applyInterest shows the card on interest in the link, with the current
// options.
func (hoverCard *RootComponent) applyInterest() {
	if hoverCard.trigger != nil {
		Interest(hoverCard.trigger.element, hoverCard.identifier, hoverCard.interest)
	}
}

// Placement sets where the card sits next to the link. It moves to the
// opposite side when there is no room.
func (hoverCard *RootComponent) Placement(placement Placement) *RootComponent {
	if hoverCard.trigger != nil && hoverCard.content != nil {
		positioner := hoverCard.content.element
		positioner.RemoveAttribute("data-style-default")
		positioner.RemoveAttribute("data-classname")
		Anchor(hoverCard.trigger.element, positioner, hoverCard.identifier+"-trigger", placement)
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
	recipe.Set(hoverCard.element, KeySize, string(size))
	return hoverCard
}

// Palette sets the colours of the link.
func (hoverCard *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(hoverCard.element, palette)
	return hoverCard
}

// Element returns the hover card's element.
func (hoverCard *RootComponent) Element() *HtmlElement { return hoverCard.element }

// Component returns the hover card for utility styles.
func (hoverCard *RootComponent) Component() *Comp { return &Comp{El: hoverCard.element} }
