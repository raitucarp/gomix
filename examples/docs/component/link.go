package component

func init() {
	Register(ComponentPage{
		Name:        "Link",
		Summary:     "A hyperlink to another page or site.",
		AlsoKnownAs: []string{"Anchor", "Hyperlink"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicLink),
			Demonstrate("Variants", linkVariants),
			Demonstrate("Within text", linkWithinText),
			Demonstrate("External", externalLink),
			Demonstrate("Palettes", linkPalettes),
			Demonstrate("Current page", currentPageLinks),
		},
		Parts: []AnatomyPart{
			Anatomy("Link", "a", "The link. External adds an icon and a note for assistive technology."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the link."),
			Keystroke("Enter", "Follows the link."),
		},
		Accessibility: []string{
			"Links are native anchors, so the browser's own behaviour stays: middle click, the context menu, and visited state.",
			"External opens a new tab with rel=\"noopener noreferrer\" and tells screen reader users so with hidden text.",
			"Current sets aria-current=\"page\", which is announced and drawn in bold.",
			"Write link text that makes sense on its own: \"Read the styling guide\" rather than \"click here\".",
		},
	})
}

func basicLink() IsComponent {
	return Link(Text("Read the styling guide")).Href("/guides/styling")
}

func linkVariants() IsComponent {
	return Div(
		Link(Text("Plain: underlined on hover")).Href("#").VariantPlain(),
		Link(Text("Underlined: always underlined")).Href("#").VariantUnderlined(),
	).Element().Style(CssFlex(), Gap(6))
}

func linkWithinText() IsComponent {
	return StyledText(
		Text("Colours come from "),
		Link(Text("Radix Colors")).Href("https://www.radix-ui.com/colors").VariantUnderlined(),
		Text(", and the component catalogue follows "),
		Link(Text("Chakra UI")).Href("https://chakra-ui.com").VariantUnderlined(),
		Text("."),
	)
}

func externalLink() IsComponent {
	return Link(Text("Open UI component research")).Href("https://open-ui.org").External()
}

func linkPalettes() IsComponent {
	return Div(
		Link(Text("Gray")).Href("#").PaletteGray(),
		Link(Text("Blue")).Href("#").PaletteBlue(),
		Link(Text("Teal")).Href("#").PaletteTeal(),
		Link(Text("Purple")).Href("#").PalettePurple(),
		Link(Text("Pink")).Href("#").PalettePink(),
	).Element().Style(CssFlex(), Gap(6))
}

func currentPageLinks() IsComponent {
	return Nav(
		Link(Text("Overview")).Href("#overview"),
		Link(Text("Components")).Href("#components").Current(),
		Link(Text("Guides")).Href("#guides"),
	).Element().Style(CssFlex(), Gap(6))
}
