package component

func init() {
	Register(ComponentPage{
		Name:        "Presence",
		Summary:     "Content that animates in and out as Alpine state changes: fading, scaling or sliding.",
		AlsoKnownAs: []string{"Transition", "Collapse and fade"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicPresence),
			Demonstrate("Animations", presenceAnimations),
			Demonstrate("Speeds", presenceSpeeds),
			Demonstrate("Present from the start", presentFromTheStart),
		},
		Playground: Play(playedPresence, presenceFrame),
		Parts: []AnatomyPart{
			Anatomy("Presence", "div", "The content; Alpine's x-show and x-transition animate it in and out."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Space", "Switches the toggles of these examples, and the state the content follows."),
		},
		Accessibility: []string{
			"Content that has left is display none, so it leaves the accessibility tree too.",
			"Readers who ask for reduced motion see the content appear and disappear without animation.",
			"Content hidden at first is cloaked until Alpine starts, so it never flashes into view.",
		},
	})
}

func basicPresence() IsComponent {
	return ShowScope("visible", false,
		ShowToggle("visible", Text("Show the message")),
		Presence("visible", PresenceCard("Your changes were saved.")),
	)
}

func presenceAnimations() IsComponent {
	return ShowScope("visible", false,
		ShowToggle("visible", Text("Show them all")),
		SimpleGrid(
			Presence("visible", PresenceCard("Fade")).AnimationFade(),
			Presence("visible", PresenceCard("Scale")).AnimationScale(),
			Presence("visible", PresenceCard("Slide from top")).AnimationSlideFromTop(),
			Presence("visible", PresenceCard("Slide from bottom")).AnimationSlideFromBottom(),
			Presence("visible", PresenceCard("Slide from start")).AnimationSlideFromStart(),
			Presence("visible", PresenceCard("Slide from end")).AnimationSlideFromEnd(),
		).Columns(3).Gap(3),
	)
}

func presenceSpeeds() IsComponent {
	return ShowScope("visible", false,
		ShowToggle("visible", Text("Show them all")),
		SimpleGrid(
			Presence("visible", PresenceCard("Fast")).SpeedFast(),
			Presence("visible", PresenceCard("Normal")).SpeedNormal(),
			Presence("visible", PresenceCard("Slow")).SpeedSlow(),
		).Columns(3).Gap(3),
	)
}

func presentFromTheStart() IsComponent {
	return ShowScope("visible", true,
		ShowToggle("visible", Text("Keep the banner")),
		Presence("visible", PresenceCard("Free shipping this week.")).Present().AnimationSlideFromTop(),
	)
}

// PresenceCard is a small panel for the presence examples.
func PresenceCard(message string) *BoxRootComponent {
	return Box(Text(message)).Style(Px(4), Py(3), RoundedMd(), Border(), BorderColor(TokenEdge), BgColor(TokenSurfaceCard))
}

// playedPresence is the message the playground shows and hides.
func playedPresence() *PresenceRootComponent {
	return Presence("visible", PresenceCard("Your changes were saved."))
}

// presenceFrame is the switch the message follows.
func presenceFrame(message *PresenceRootComponent) IsComponent {
	return ShowScope("visible", false,
		ShowToggle("visible", Text("Show the message")),
		message,
	)
}
