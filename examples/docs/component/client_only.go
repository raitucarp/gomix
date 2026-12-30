package component

func init() {
	Register(ComponentPage{
		Name:        "ClientOnly",
		Summary:     "Content shown only once Alpine has started in the browser, with a fallback until then and without JavaScript.",
		AlsoKnownAs: []string{"No SSR", "Hydration boundary"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicClientOnly),
			Demonstrate("Without a fallback", clientOnlyWithoutFallback),
			Demonstrate("Controls that need JavaScript", clientOnlyControls),
		},
		Parts: []AnatomyPart{
			Anatomy("ClientOnly", "div", "Starts Alpine for its content; adds no box."),
			Anatomy("Content", "div", "Cloaked until Alpine starts."),
			Anatomy("Fallback", "div", "Shown while the content is cloaked: before Alpine starts, and for good without JavaScript."),
		},
		Accessibility: []string{
			"Exactly one of content and fallback is displayed at a time; the other is display none.",
			"Give the fallback the same meaning as the content, such as a link or a plain value, so the page works without JavaScript.",
		},
	})
}

func basicClientOnly() IsComponent {
	return ClientOnly(Text("Alpine is running: this text is shown in the browser.")).
		Fallback(Text("Loading…"))
}

func clientOnlyWithoutFallback() IsComponent {
	return ClientOnly(Text("Only readers with JavaScript see this line."))
}

func clientOnlyControls() IsComponent {
	return ClientOnly(
		ShowScope("open", false,
			ShowToggle("open", Text("Reveal the answer")),
			Show(false, Text("Forty-two.")).Bind("open"),
		),
	).Fallback(Text("The answer is forty-two."))
}
