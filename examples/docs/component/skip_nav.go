package component

func init() {
	Register(ComponentPage{
		Name:        "SkipNav",
		Summary:     "A link, hidden until focused, that lets keyboard users jump past the navigation to the main content.",
		AlsoKnownAs: []string{"Skip link", "Skip to content"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicSkipNav),
			Demonstrate("Custom label and target", skipNavCustomTarget),
			Demonstrate("Palettes", skipNavPalettes),
		},
		Parts: []AnatomyPart{
			Anatomy("SkipNav", "a", "The link; visually hidden until it has focus, then pinned to the top of the window."),
			Anatomy("SkipNavContent", "div", "The target: where focus lands, with tabindex -1 so it can take focus."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "From the top of the page, focuses and reveals the link."),
			Keystroke("Enter", "Follows the link and moves focus to the main content."),
		},
		Accessibility: []string{
			"Put the link first in the body, so it is the first thing a keyboard or screen reader user reaches.",
			"The link stays in the accessibility tree while hidden, so screen readers list it.",
		},
	})
}

func basicSkipNav() IsComponent {
	return Div(
		SkipNav(),
		Text("Press Tab inside this example to reveal the link."),
		SkipNavContent(Text("The main content.")),
	).Element().Style(CssGrid(), Gap(2))
}

func skipNavCustomTarget() IsComponent {
	return Div(
		SkipNav(Text("Skip to search results")).Target("search-results"),
		SkipNavContent(Text("Twelve results.")).Id("search-results"),
	).Element().Style(CssGrid(), Gap(2))
}

func skipNavPalettes() IsComponent {
	return Div(
		SkipNav(Text("Skip (blue)")).PaletteBlue().Target("palette-target"),
		SkipNav(Text("Skip (green)")).PaletteGreen().Target("palette-target"),
		SkipNav(Text("Skip (purple)")).PalettePurple().Target("palette-target"),
		Text("Press Tab to focus each link in turn."),
		SkipNavContent(Text("The target.")).Id("palette-target"),
	).Element().Style(CssGrid(), Gap(2))
}
