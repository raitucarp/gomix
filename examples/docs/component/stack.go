package component

func init() {
	Register(ComponentPage{
		Name:        "Stack",
		Summary:     "Children in a column or a row with even space between them, and optionally a line between each pair.",
		AlsoKnownAs: []string{"HStack", "VStack", "Stack layout (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicStack),
			Demonstrate("Horizontal", horizontalStack),
			Demonstrate("HStack and VStack", hstackAndVstack),
			Demonstrate("Separator", stackSeparator),
			Demonstrate("Responsive direction", responsiveStack),
		},
		Parts: []AnatomyPart{
			Anatomy("Stack", "div", "Lays its children out with even gaps."),
			Anatomy("HStack", "div", "A stack laid out as a row, its children centred vertically."),
			Anatomy("VStack", "div", "A stack laid out as a column, its children centred horizontally."),
			Anatomy("separator", "hr", "The line Separator puts between each pair of children."),
		},
		Accessibility: []string{
			"Separators are hr elements, announced as separators; in a row they carry aria-orientation=\"vertical\".",
		},
	})
}

func basicStack() IsComponent {
	return Stack(LayoutTile("Order placed"), LayoutTile("Shipped"), LayoutTile("Delivered")).Gap(3)
}

func horizontalStack() IsComponent {
	return Stack(LayoutTile("Order placed"), LayoutTile("Shipped"), LayoutTile("Delivered")).DirectionRow().Gap(3)
}

func hstackAndVstack() IsComponent {
	return VStack(
		HStack(LayoutTile("Ada Lovelace"), LayoutTile("Admin")).Gap(2),
		HStack(LayoutTile("Grace Hopper"), LayoutTile("Editor")).Gap(2),
	).Gap(4)
}

func stackSeparator() IsComponent {
	return Stack(
		Stack(StyledText(Text("Profile")), StyledText(Text("Billing")), StyledText(Text("Notifications"))).Gap(3).Separator(),
		HStack(StyledText(Text("Terms")), StyledText(Text("Privacy")), StyledText(Text("Cookies"))).Gap(3).Separator(),
	).Gap(8)
}

func responsiveStack() IsComponent {
	return Stack(LayoutTile("Photo"), LayoutTile("Caption"), LayoutTile("Comments")).
		Gap(3).Component().StyleMd(FlexRow())
}
