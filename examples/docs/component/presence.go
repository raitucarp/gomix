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
		Presence("visible", presenceCard("Your changes were saved.")),
	)
}

func presenceAnimations() IsComponent {
	return ShowScope("visible", false,
		ShowToggle("visible", Text("Show them all")),
		Div(
			Presence("visible", presenceCard("Fade")).AnimationFade(),
			Presence("visible", presenceCard("Scale")).AnimationScale(),
			Presence("visible", presenceCard("Slide from top")).AnimationSlideFromTop(),
			Presence("visible", presenceCard("Slide from bottom")).AnimationSlideFromBottom(),
			Presence("visible", presenceCard("Slide from start")).AnimationSlideFromStart(),
			Presence("visible", presenceCard("Slide from end")).AnimationSlideFromEnd(),
		).Element().Style(CssGrid(), GridCols(3), Gap(3)),
	)
}

func presenceSpeeds() IsComponent {
	return ShowScope("visible", false,
		ShowToggle("visible", Text("Show them all")),
		Div(
			Presence("visible", presenceCard("Fast")).SpeedFast(),
			Presence("visible", presenceCard("Normal")).SpeedNormal(),
			Presence("visible", presenceCard("Slow")).SpeedSlow(),
		).Element().Style(CssGrid(), GridCols(3), Gap(3)),
	)
}

func presentFromTheStart() IsComponent {
	return ShowScope("visible", true,
		ShowToggle("visible", Text("Keep the banner")),
		Presence("visible", presenceCard("Free shipping this week.")).Present().AnimationSlideFromTop(),
	)
}

// presenceCard is a small panel for the examples.
func presenceCard(message string) IsComponent {
	return Div(Text(message)).Element().
		Style(Px(4), Py(3), RoundedMd(), Border(), BorderColor(TokenEdge), BgColor(TokenSurfaceCard))
}
