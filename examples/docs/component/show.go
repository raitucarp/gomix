package component

func init() {
	Register(ComponentPage{
		Name:        "Show",
		Summary:     "Content rendered only when a condition holds, with a fallback otherwise; decided in Go or by Alpine state in the browser.",
		AlsoKnownAs: []string{"Conditional rendering", "If / else"},
		Examples: []Demonstration{
			Demonstrate("Condition in Go", basicShow),
			Demonstrate("Fallback", showFallback),
			Demonstrate("Bound to browser state", boundShow),
			Demonstrate("Bound with a fallback", boundShowFallback),
			Demonstrate("Several shows on one state", showSharedState),
		},
		Parts: []AnatomyPart{
			Anatomy("Show", "none or div", "Nothing when decided in Go; bound to state, a wrapper that adds no box and holds both branches."),
			Anatomy("Content", "div", "The branch shown while the condition holds; Alpine's x-show switches it."),
			Anatomy("Fallback", "div", "The branch shown otherwise."),
			Anatomy("ShowScope", "div", "Declares a piece of Alpine state, and its starting value, for what it holds."),
			Anatomy("ShowToggle", "label", "A labelled native checkbox that switches the state."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Space", "Switches a ShowToggle's checkbox, and the state it is bound to."),
		},
		Accessibility: []string{
			"Decided in Go, only the chosen branch is in the page, so assistive technology never meets the other.",
			"Bound to state, the hidden branch is display none, which removes it from the accessibility tree.",
			"The Go condition is the state of the first paint, so the right branch shows before Alpine starts.",
		},
	})
}

func basicShow() IsComponent {
	signedIn := true
	return Show(signedIn, Text("Welcome back."))
}

func showFallback() IsComponent {
	cartItems := 0
	return Show(cartItems > 0, Text("Ready to check out.")).
		Fallback(Text("Your cart is empty."))
}

func boundShow() IsComponent {
	return ShowScope("details", false,
		ShowToggle("details", Text("Show details")),
		Show(false, Text("Ships in two working days from our Jakarta warehouse.")).Bind("details"),
	)
}

func boundShowFallback() IsComponent {
	return ShowScope("annual", true,
		ShowToggle("annual", Text("Bill yearly")),
		Show(true, Text("120 dollars a year, two months free.")).
			Fallback(Text("12 dollars a month.")).
			Bind("annual"),
	)
}

func showSharedState() IsComponent {
	return ShowScope("advanced", false,
		ShowToggle("advanced", Text("Advanced settings")),
		Show(false, Text("Cache size: 512 MB")).Bind("advanced"),
		Show(false, Text("Log level: debug")).Bind("advanced"),
		Show(false, Text("Turn on advanced settings to change them.")).Bind("!advanced"),
	)
}
