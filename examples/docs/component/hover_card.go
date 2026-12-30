package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "HoverCard",
		Summary:     "A card of details that appears while a link is hovered or focused, such as a profile behind a name.",
		AlsoKnownAs: []string{"Preview card", "Interest invoker (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicHoverCard),
			Demonstrate("In a sentence", hoverCardInSentence),
			Demonstrate("Placements", hoverCardPlacements),
			Demonstrate("Delays", hoverCardDelays),
		},
		Parts: []AnatomyPart{
			Anatomy("HoverCard", "span", "Holds the link and the card, and the card's options."),
			Anatomy("HoverCardTrigger", "a", "The link whose details the card shows."),
			Anatomy("HoverCardContent", "span[popover=hint]", "The card, anchored to the link. A span, so the card can sit in a sentence."),
			Anatomy("HoverCardArrow", "span", "Points from the card to the link."),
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
	return HoverCard("ada-card",
		HoverCardTrigger("#ada", Text("@ada")),
		HoverCardContent(
			HoverCardArrow(),
			Stack(
				StyledText(Text("Ada Lovelace")).AsStrong(),
				StyledText(Text("Writes about engines and numbers. 1,815 followers.")),
			).Gap(1),
		),
	)
}

func hoverCardInSentence() IsComponent {
	return StyledText(
		Text("Written by "),
		ProfileHoverCard("grace-sentence-card", "@grace"),
		Text(", 10 December."),
	)
}

func hoverCardPlacements() IsComponent {
	return Wrap(
		ProfileHoverCard("card-top", "Top").PlacementTop(),
		ProfileHoverCard("card-right", "Right").PlacementRight(),
		ProfileHoverCard("card-bottom", "Bottom").PlacementBottom(),
		ProfileHoverCard("card-left", "Left").PlacementLeft(),
	).Gap(6).JustifyCenter().Component().Py(16)
}

func hoverCardDelays() IsComponent {
	return HStack(
		ProfileHoverCard("card-quick", "Quick").OpenDelay(100*time.Millisecond).CloseDelay(100*time.Millisecond),
		ProfileHoverCard("card-slow", "Slow").OpenDelay(1500*time.Millisecond),
	).Gap(6)
}

// ProfileHoverCard is the hover card the placement and delay examples
// show: a link labelled label whose card is about Grace Hopper.
func ProfileHoverCard(identifier string, label string) *HoverCardRootComponent {
	return HoverCard(identifier,
		HoverCardTrigger("#"+identifier, Text(label)),
		HoverCardContent(HoverCardArrow(), Text("Grace Hopper wrote the first compiler.")),
	)
}
