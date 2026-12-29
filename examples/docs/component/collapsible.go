package component

func init() {
	Register(ComponentPage{
		Name:        "Collapsible",
		Summary:     "A heading that shows or hides one section of content.",
		AlsoKnownAs: []string{"Disclosure (Open UI)", "Expander", "Show more"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCollapsible),
			Demonstrate("Open at first", openCollapsible),
			Demonstrate("Partly collapsed", partlyCollapsed),
			Demonstrate("Disabled", disabledCollapsible),
			Demonstrate("Palettes", collapsiblePalettes),
		},
		Parts: []AnatomyPart{
			Anatomy("Collapsible", "details", "Holds the trigger and the content, and whether it is open."),
			Anatomy("CollapsibleTrigger", "summary", "The heading; opens and closes the content."),
			Anatomy("CollapsibleIndicator", "span", "A chevron that turns when the content opens."),
			Anatomy("CollapsibleContent", "div", "The section shown when the collapsible is open."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "Opens or closes the content."),
			Keystroke("Tab", "Moves focus to the trigger, then into the open content."),
		},
		Accessibility: []string{
			"The collapsible is a native details element, so its trigger is announced as expandable, works without JavaScript, and the browser's find in page opens it on a match.",
			"A disabled collapsible keeps its trigger visible but takes it out of the focus order and marks it aria-disabled.",
			"The opening animation is turned off for readers who prefer reduced motion.",
		},
	})
}

func basicCollapsible() IsComponent {
	return Collapsible(
		CollapsibleTrigger(Text("What is included in the plan?"), CollapsibleIndicator()),
		CollapsibleContent(
			P(Text("Unlimited projects, five team members and 20 GB of storage.")),
			P(Text("Upgrade at any time; the difference is charged by the day.")),
		),
	)
}

func openCollapsible() IsComponent {
	return Collapsible(
		CollapsibleTrigger(Text("Release notes for version 2.1"), CollapsibleIndicator()),
		CollapsibleContent(Ul(
			Li(Text("Dark mode follows the system setting.")),
			Li(Text("Tables can be sorted by any column.")),
			Li(Text("Exports keep their formatting.")),
		)),
	).DefaultOpen()
}

func partlyCollapsed() IsComponent {
	return Collapsible(
		CollapsibleTrigger(Text("Read the full review"), CollapsibleIndicator()),
		CollapsibleContent(
			P(Text("The new edition keeps everything that made the first one a classic: short chapters, clear diagrams and exercises that build on each other.")),
			P(Text("What it adds is a long section on testing, written with the same patience, and a set of worked projects that tie the chapters together.")),
			P(Text("If you own the first edition, the new chapters alone are worth the price.")),
		),
	).CollapsedHeight(Rem(3))
}

func disabledCollapsible() IsComponent {
	return Collapsible(
		CollapsibleTrigger(Text("Billing history (administrators only)"), CollapsibleIndicator()),
		CollapsibleContent(Text("No invoices yet.")),
	).Disabled()
}

func collapsiblePalettes() IsComponent {
	question := func(title string, answer string) *CollapsibleRootComponent {
		return Collapsible(
			CollapsibleTrigger(Text(title), CollapsibleIndicator()),
			CollapsibleContent(Text(answer)),
		)
	}
	return Div(
		question("Blue", "The focus ring takes the palette's colour.").PaletteBlue(),
		question("Green", "Tab to the trigger to see it.").PaletteGreen(),
		question("Pink", "Every component takes a palette the same way.").PalettePink(),
	).Element().Style(CssGrid(), Gap(4))
}
