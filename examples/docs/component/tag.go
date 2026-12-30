package component

func init() {
	Register(ComponentPage{
		Name:        "Tag",
		Summary:     "A compact label for a keyword or a choice, which can be removed.",
		AlsoKnownAs: []string{"Chip", "Token", "Pill", "Chip (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicTag),
			Demonstrate("Variants", tagVariants),
			Demonstrate("Sizes", tagSizes),
			Demonstrate("Palettes", tagPalettes),
			Demonstrate("Start and end elements", tagWithElements),
			Demonstrate("Removable", removableTags),
		},
		Parts: []AnatomyPart{
			Anatomy("Tag", "span", "Holds the tag's parts."),
			Anatomy("TagStartElement", "span", "What the tag shows before its label, such as an icon or an avatar."),
			Anatomy("TagLabel", "span", "The tag's text, cut to one line."),
			Anatomy("TagEndElement", "span", "What the tag shows after its label."),
			Anatomy("TagCloseTrigger", "button", "Removes the tag."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the next close trigger."),
			Keystroke("Enter, Space", "Removes the tag of the focused close trigger, and moves focus to the next tag's."),
		},
		Accessibility: []string{
			"The close trigger is a native button named \"Remove\", or a name given with Label, such as \"Remove design\".",
			"Removing a tag dispatches a cancelable \"tag-close\" event, so the page can keep the tag or remove it on the server.",
			"After a removal, focus moves to the next tag's close trigger, so keyboard users stay in the list.",
		},
	})
}

func basicTag() IsComponent {
	return Tag(TagLabel(Text("Design")))
}

func tagVariants() IsComponent {
	return Div(
		Tag(TagLabel(Text("Surface"))).VariantSurface(),
		Tag(TagLabel(Text("Subtle"))).VariantSubtle(),
		Tag(TagLabel(Text("Solid"))).VariantSolid(),
		Tag(TagLabel(Text("Outline"))).VariantOutline(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3))
}

func tagSizes() IsComponent {
	return Div(
		Tag(TagLabel(Text("Small"))).SizeSmall(),
		Tag(TagLabel(Text("Medium"))).SizeMedium(),
		Tag(TagLabel(Text("Large"))).SizeLarge(),
		Tag(TagLabel(Text("Extra large"))).SizeExtraLarge(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func tagPalettes() IsComponent {
	return Div(
		Tag(TagLabel(Text("Go"))).PaletteBlue(),
		Tag(TagLabel(Text("Rust"))).PaletteOrange(),
		Tag(TagLabel(Text("Python"))).PaletteYellow(),
		Tag(TagLabel(Text("Ruby"))).PaletteRed(),
		Tag(TagLabel(Text("Elixir"))).PalettePurple(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3))
}

func tagWithElements() IsComponent {
	return Div(
		Tag(TagStartElement(Icon(LuHash())), TagLabel(Text("announcements"))),
		Tag(TagLabel(Text("Downloads")), TagEndElement(Text("12"))).VariantOutline(),
		Tag(TagStartElement(Icon(LuMapPin())), TagLabel(Text("Lisbon, Portugal"))).PaletteGreen(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3))
}

func removableTags() IsComponent {
	return Div(
		Tag(TagLabel(Text("Design")), TagCloseTrigger().Label("Remove design")),
		Tag(TagLabel(Text("Engineering")), TagCloseTrigger().Label("Remove engineering")),
		Tag(TagLabel(Text("Marketing")), TagCloseTrigger().Label("Remove marketing")),
		Tag(TagLabel(Text("Required")), TagCloseTrigger().Label("Remove required").Disabled()),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3))
}
