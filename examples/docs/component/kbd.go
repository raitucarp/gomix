package component

func init() {
	Register(ComponentPage{
		Name:        "Kbd",
		Summary:     "A key, or a combination of keys, for the reader to press.",
		AlsoKnownAs: []string{"Keyboard key", "Shortcut"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicKbd),
			Demonstrate("Combinations", kbdCombinations),
			Demonstrate("Variants", kbdVariants),
			Demonstrate("Sizes", kbdSizes),
			Demonstrate("Palettes", kbdPalettes),
			Demonstrate("Within text", kbdWithinText),
		},
		Parts: []AnatomyPart{
			Anatomy("Kbd", "kbd", "One key."),
			Anatomy("KbdGroup", "kbd", "A combination: keys nested in one kbd element, with a separator between them."),
		},
		Accessibility: []string{
			"Keys are native kbd elements, and a combination nests them, the HTML way of writing keys pressed together.",
			"The separator is real text, so a screen reader reads \"Ctrl plus K\".",
		},
	})
}

func basicKbd() IsComponent {
	return Kbd(Text("Esc"))
}

func kbdCombinations() IsComponent {
	return Div(
		KbdGroup(Kbd(Text("Ctrl")), Kbd(Text("K"))),
		KbdGroup(Kbd(Text("⌘")), Kbd(Text("Shift")), Kbd(Text("P"))),
		KbdGroup(Kbd(Text("G")), Kbd(Text("I"))).Separator("then"),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(6))
}

func kbdVariants() IsComponent {
	return Div(
		Kbd(Text("Raised")).VariantRaised(),
		Kbd(Text("Solid")).VariantSolid(),
		Kbd(Text("Subtle")).VariantSubtle(),
		Kbd(Text("Outline")).VariantOutline(),
		Kbd(Text("Surface")).VariantSurface(),
		Kbd(Text("Plain")).VariantPlain(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(4))
}

func kbdSizes() IsComponent {
	return Div(
		KbdGroup(Kbd(Text("Ctrl")), Kbd(Text("C"))).SizeSmall(),
		KbdGroup(Kbd(Text("Ctrl")), Kbd(Text("C"))).SizeMedium(),
		KbdGroup(Kbd(Text("Ctrl")), Kbd(Text("C"))).SizeLarge(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(6))
}

func kbdPalettes() IsComponent {
	return Div(
		Kbd(Text("Enter")).PaletteGray(),
		Kbd(Text("Enter")).PaletteBlue(),
		Kbd(Text("Enter")).PaletteGreen(),
		Kbd(Text("Enter")).PaletteRed(),
		KbdGroup(Kbd(Text("Alt")), Kbd(Text("F4"))).PalettePurple(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(4))
}

func kbdWithinText() IsComponent {
	return StyledText(
		Text("Press "),
		Kbd(Text("Tab")).SizeSmall(),
		Text(" to reach the search box, then "),
		KbdGroup(Kbd(Text("Shift")), Kbd(Text("Enter"))).SizeSmall(),
		Text(" to search in a new tab."),
	).Element().Style(Leading(8))
}
