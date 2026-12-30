package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "HoverCard",
		Summary:     "A card of details that appears while a link is hovered or focused, such as a profile behind a name.",
		AlsoKnownAs: []string{"Preview card", "Interest invoker (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicHoverCard),
			Demonstrate("Placements", hoverCardPlacements),
			Demonstrate("Delays", hoverCardDelays),
		},
		Parts: []AnatomyPart{
			Anatomy("HoverCard", "span", "Holds the link and the card, and the card's options."),
			Anatomy("HoverCardTrigger", "a", "The link whose details the card shows."),
			Anatomy("HoverCardContent", "div[popover=hint]", "The card, anchored to the link."),
			Anatomy("HoverCardArrow", "div", "Points from the card to the link."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Focusing the link shows the card after its delay; moving focus away hides it."),
			Keystroke("Escape", "Hides the card."),
		},
		Accessibility: []string{
			"The link points at the card with interestfor where browsers support interest invokers, and a small script does the same elsewhere.",
			"The card is linked to the link through aria-details, so assistive technology can reach it.",
			"The card only adds to the link: what it shows must also be on the page the link opens.",
		},
	})
}

func basicHoverCard() IsComponent {
	return Div(
		Text("Written by "),
		HoverCard("ada-card",
			HoverCardTrigger("#ada", Text("@ada")),
			HoverCardContent(
				HoverCardArrow(),
				Div(
					Strong(Text("Ada Lovelace")),
					Div(Text("Writes about engines and numbers. 1,815 followers.")),
				).Element().Style(CssGrid(), Gap(1)),
			),
		),
		Text(", 10 December."),
	)
}

func hoverCardPlacements() IsComponent {
	return Div(
		profileCard("card-top", "Top").PlacementTop(),
		profileCard("card-right", "Right").PlacementRight(),
		profileCard("card-bottom", "Bottom").PlacementBottom(),
		profileCard("card-left", "Left").PlacementLeft(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(6), Py(16), JustifyCenter())
}

func hoverCardDelays() IsComponent {
	return Div(
		profileCard("card-quick", "Quick").OpenDelay(100*time.Millisecond).CloseDelay(100*time.Millisecond),
		profileCard("card-slow", "Slow").OpenDelay(1500*time.Millisecond),
	).Element().Style(CssFlex(), Gap(6))
}

// profileCard is the hover card the placement and delay examples show.
func profileCard(identifier string, label string) *HoverCardRootComponent {
	return HoverCard(identifier,
		HoverCardTrigger("#"+identifier, Text(label)),
		HoverCardContent(HoverCardArrow(), Text("Grace Hopper wrote the first compiler.")),
	)
}
