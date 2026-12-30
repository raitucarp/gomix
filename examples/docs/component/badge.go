package component

func init() {
	Register(ComponentPage{
		Name:        "Badge",
		Summary:     "A short label that highlights a status or a category.",
		AlsoKnownAs: []string{"Label", "Pill", "Badge (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicBadge),
			Demonstrate("Variants", badgeVariants),
			Demonstrate("Sizes", badgeSizes),
			Demonstrate("Palettes", badgePalettes),
			Demonstrate("With an icon", badgeWithIcon),
			Demonstrate("Next to a heading", badgeInHeading),
		},
		Parts: []AnatomyPart{
			Anatomy("Badge", "span", "The label, with any icon inside it."),
		},
		Accessibility: []string{
			"A badge is a plain span: its text is read in place, as part of the sentence or heading around it.",
			"Colour alone does not carry meaning: keep the status in the badge's text, such as \"Paid\" or \"Overdue\".",
		},
	})
}

func basicBadge() IsComponent {
	return Badge(Text("New"))
}

func badgeVariants() IsComponent {
	return Div(
		Badge(Text("Solid")).VariantSolid(),
		Badge(Text("Subtle")).VariantSubtle(),
		Badge(Text("Outline")).VariantOutline(),
		Badge(Text("Surface")).VariantSurface(),
		Badge(Text("Plain")).VariantPlain(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3))
}

func badgeSizes() IsComponent {
	return Div(
		Badge(Text("Extra small")).SizeExtraSmall(),
		Badge(Text("Small")).SizeSmall(),
		Badge(Text("Medium")).SizeMedium(),
		Badge(Text("Large")).SizeLarge(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3))
}

func badgePalettes() IsComponent {
	return Div(
		Badge(Text("Draft")).PaletteGray(),
		Badge(Text("Paid")).PaletteGreen(),
		Badge(Text("Pending")).PaletteYellow(),
		Badge(Text("Overdue")).PaletteRed(),
		Badge(Text("Shipped")).PaletteBlue(),
		Badge(Text("Beta")).PalettePurple(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(3))
}

func badgeWithIcon() IsComponent {
	return Div(
		Badge(Icon(LuBadgeCheck()), Text("Verified")).VariantSolid().PaletteBlue(),
		Badge(Icon(LuStar()), Text("Featured")).VariantSurface().PaletteYellow(),
	).Element().Style(CssFlex(), Gap(3))
}

func badgeInHeading() IsComponent {
	return H3(
		Text("Release notes "),
		Badge(Text("v2.0")).VariantOutline().PaletteGreen().SizeMedium(),
	).Element().Style(TextXl(), FontSemibold(), CssFlex(), ItemsCenter(), Gap(2))
}
