package component

func init() {
	Register(ComponentPage{
		Name:        "Splitter",
		Summary:     "Panels side by side or stacked, with a handle between each pair to resize them by pointer or keyboard.",
		AlsoKnownAs: []string{"Window splitter (WAI-ARIA)", "Resizable panels", "Split view"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicSplitter),
			Demonstrate("Limits", splitterLimits),
			Demonstrate("Vertical", verticalSplitter),
			Demonstrate("Several panels", splitterPanels),
			Demonstrate("Disabled handle", disabledSplitter),
		},
		Parts: []AnatomyPart{
			Anatomy("Splitter", "div", "Lays out the panels and holds the resizing behaviour."),
			Anatomy("SplitterPanel", "div", "One area, sized in percent, with optional limits."),
			Anatomy("SplitterResizeTrigger", "div", "The handle between two panels: a focusable separator."),
			Anatomy("indicator", "span", "The grip drawn in the middle of a handle."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the next handle."),
			Keystroke("Arrow Left, Arrow Right", "Shrinks or grows the panel before a vertical handle."),
			Keystroke("Arrow Up, Arrow Down", "Shrinks or grows the panel above a horizontal handle."),
			Keystroke("Home, End", "Makes the panel before the handle as small or as large as it can be."),
			Keystroke("Enter", "Collapses the panel before the handle to its smallest size, or restores it."),
		},
		Accessibility: []string{
			"Each handle has role=\"separator\", aria-controls pointing at the panel before it, and aria-valuenow, aria-valuemin and aria-valuemax giving that panel's size in percent.",
			"Name each handle with Label, as in \"Resize sidebar\".",
			"Panels are laid out by CSS from their sizes, so the page renders correctly before any script runs.",
		},
	})
}

func basicSplitter() IsComponent {
	return Splitter(
		SplitterPanel("files", splitterPane("Files")).DefaultSize(30),
		SplitterResizeTrigger().Label("Resize files"),
		SplitterPanel("editor", splitterPane("Editor")),
	).Element().Style(H(48), Border(), BorderColor(TokenBorder), RoundedLg())
}

func splitterLimits() IsComponent {
	return Splitter(
		SplitterPanel("sidebar", splitterPane("Between 20% and 40%")).DefaultSize(25).MinSize(20).MaxSize(40),
		SplitterResizeTrigger().Label("Resize sidebar"),
		SplitterPanel("content", splitterPane("Content")).MinSize(50),
	).Element().Style(H(48), Border(), BorderColor(TokenBorder), RoundedLg())
}

func verticalSplitter() IsComponent {
	return Splitter(
		SplitterPanel("query", splitterPane("Query")),
		SplitterResizeTrigger().Label("Resize query"),
		SplitterPanel("results", splitterPane("Results")),
	).OrientationVertical().Element().Style(H(64), Border(), BorderColor(TokenBorder), RoundedLg())
}

func splitterPanels() IsComponent {
	return Splitter(
		SplitterPanel("navigation", splitterPane("Navigation")).DefaultSize(20),
		SplitterResizeTrigger().Label("Resize navigation"),
		SplitterPanel("list", splitterPane("Messages")).DefaultSize(30),
		SplitterResizeTrigger().Label("Resize messages"),
		SplitterPanel("message", splitterPane("Reading pane")),
	).KeyboardStep(10).Element().Style(H(48), Border(), BorderColor(TokenBorder), RoundedLg())
}

func disabledSplitter() IsComponent {
	return Splitter(
		SplitterPanel("map", splitterPane("Map")),
		SplitterResizeTrigger().Label("Resize map").Disabled(),
		SplitterPanel("details", splitterPane("Details")),
	).Element().Style(H(40), Border(), BorderColor(TokenBorder), RoundedLg())
}

// splitterPane is a panel's centred label, filling the panel.
func splitterPane(label string) IsComponent {
	return Center(Text(label)).Element().Style(HFull(), TextSm(), TextColor(TokenFgMuted))
}
