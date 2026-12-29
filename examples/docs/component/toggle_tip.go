package component

func init() {
	Register(ComponentPage{
		Name:        "ToggleTip",
		Summary:     "A small info button that shows a short explanation when clicked, for help text that must work by touch and keyboard.",
		AlsoKnownAs: []string{"Info tip", "Toggletip"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicToggleTip),
			Demonstrate("Next to a label", labelledToggleTip),
			Demonstrate("Sizes", toggleTipSizes),
			Demonstrate("With a text button", textToggleTip),
		},
		Parts: []AnatomyPart{
			Anatomy("ToggleTip", "span", "Holds the button and the tip, and the tip's options."),
			Anatomy("ToggleTipTrigger", "button", "Shows and hides the tip; an info glyph unless given children."),
			Anatomy("ToggleTipContent", "div[popover]", "The tip, anchored to the button."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "On the button, shows or hides the tip."),
			Keystroke("Escape", "Hides the tip and returns focus to the button."),
		},
		Accessibility: []string{
			"Unlike a tooltip, the tip opens on click, so it works on touch screens and its text can be read at leisure.",
			"The tip has the status role, so screen readers announce it when it appears.",
			"The info button is labelled \"More information\" unless given another label.",
		},
	})
}

func basicToggleTip() IsComponent {
	return ToggleTip("storage-tip",
		ToggleTipTrigger(),
		ToggleTipContent(Text("Storage is shared by all your devices.")),
	)
}

func labelledToggleTip() IsComponent {
	return Div(
		Span(Text("Two-factor authentication")),
		ToggleTip("two-factor-tip",
			ToggleTipTrigger().Label("About two-factor authentication"),
			ToggleTipContent(Text("Sign-ins need a code from your phone as well as your password.")),
		).PlacementRight().ShowArrow(),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(2))
}

func toggleTipSizes() IsComponent {
	return Div(
		ToggleTip("tip-extra-small", ToggleTipTrigger(), ToggleTipContent(Text("A tip in the extra small size."))).SizeExtraSmall(),
		ToggleTip("tip-small", ToggleTipTrigger(), ToggleTipContent(Text("A tip in the small size, which fits a sentence or two."))).SizeSmall(),
		ToggleTip("tip-medium", ToggleTipTrigger(), ToggleTipContent(Text("A tip in the medium size, which fits a sentence or two."))).SizeMedium(),
		ToggleTip("tip-large", ToggleTipTrigger(), ToggleTipContent(Text("A tip in the large size, for a longer explanation of a setting."))).SizeLarge(),
	).Element().Style(CssFlex(), Gap(4))
}

func textToggleTip() IsComponent {
	return ToggleTip("why-tip",
		ToggleTipTrigger(Text("Why do we ask?")).Label("Why do we ask for your birthday?"),
		ToggleTipContent(Text("We use your birthday to confirm your age. It is never shown.")),
	)
}
