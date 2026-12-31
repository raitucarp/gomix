package component

func init() {
	Register(ComponentPage{
		Name:        "List",
		Summary:     "A list of items, with bullets, numbers or an icon per item.",
		AlsoKnownAs: []string{"List (Open UI)", "Bulleted list", "Numbered list"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicList),
			Demonstrate("Ordered", orderedList),
			Demonstrate("Marker styles", listMarkerStyles),
			Demonstrate("Icons", listWithIcons),
			Demonstrate("An icon per item", listWithItemIcons),
			Demonstrate("Nested", nestedList),
		},
		Parts: []AnatomyPart{
			Anatomy("List", "ul", "The list; Ordered renders an ol."),
			Anatomy("ListItem", "li", "One item; it may hold a nested list."),
			Anatomy("indicator", "span", "The icon drawn in place of an item's marker, hidden from assistive technology."),
		},
		Accessibility: []string{
			"Lists are native ul, ol and li elements, so screen readers announce the number of items and each item's position.",
			"Indicator icons are decorative: write the meaning in the item's text, not only in its icon.",
		},
	})
}

func basicList() IsComponent {
	return List(
		ListItem(Text("Typed HTML: every element is a Go builder.")),
		ListItem(Text("Utility styles compiled to scoped CSS.")),
		ListItem(Text("Components styled by recipes.")),
	)
}

func orderedList() IsComponent {
	return List(
		ListItem(Text("Install gomix.")),
		ListItem(Text("Write main.go.")),
		ListItem(Text("Run go run .")),
	).Ordered()
}

func listMarkerStyles() IsComponent {
	return SimpleGrid(
		List(ProjectStepListItems()...).MarkerCircle(),
		List(ProjectStepListItems()...).MarkerSquare(),
		List(ProjectStepListItems()...).Ordered().MarkerDecimalLeadingZero(),
		List(ProjectStepListItems()...).Ordered().MarkerLowerAlpha(),
		List(ProjectStepListItems()...).Ordered().MarkerUpperRoman(),
		List(ProjectStepListItems()...).MarkerNone(),
	).Columns(3).Gap(6)
}

func listWithIcons() IsComponent {
	return List(
		ListItem(Text("Server rendering and static generation from the same code")),
		ListItem(Text("Dark mode for every component")),
		ListItem(Text("No JavaScript build step")),
	).IndicatorCheck().PaletteGreen()
}

func listWithItemIcons() IsComponent {
	return List(
		ListItem(Text("Unlimited pages")).IndicatorCheck(),
		ListItem(Text("Custom domains")).IndicatorCheck(),
		ListItem(Text("Priority support")).IndicatorClose(),
		ListItem(Text("Read the plan details before upgrading")).IndicatorInfo(),
	).PaletteBlue()
}

func nestedList() IsComponent {
	return List(
		ListItem(Text("Layout"),
			List(ListItem(Text("Box")), ListItem(Text("Flex")), ListItem(Text("Grid"))).MarkerCircle(),
		),
		ListItem(Text("Typography"),
			List(ListItem(Text("Text")), ListItem(Text("Heading")), ListItem(Text("Link"))).MarkerCircle(),
		),
	)
}

// ProjectStepListItems are the items the marker example lists: Plan, Build
// and Ship, made afresh for each list.
func ProjectStepListItems() []*ListItemComponent {
	return []*ListItemComponent{ListItem(Text("Plan")), ListItem(Text("Build")), ListItem(Text("Ship"))}
}
