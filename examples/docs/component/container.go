package component

func init() {
	Register(ComponentPage{
		Name:        "Container",
		Summary:     "A centred column of content whose width is capped at a size preset, with padding at the sides.",
		AlsoKnownAs: []string{"Wrapper", "Page width"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicContainer),
			Demonstrate("Sizes", containerSizes),
			Demonstrate("Fluid", fluidContainer),
			Demonstrate("Centred content", containerCenterContent),
		},
		Parts: []AnatomyPart{
			Anatomy("Container", "div", "Caps the width of its children and centres them."),
		},
		Accessibility: []string{
			"A container is a div with no role; put it inside the page's main, header or footer landmarks.",
		},
	})
}

func basicContainer() IsComponent {
	return Container(
		layoutTile("Up to 90rem wide, with padding that grows with the screen."),
	).Element().Style(BgColor(TokenSurfaceSoft))
}

func containerSizes() IsComponent {
	return Stack(
		Container(layoutTile("Small: 48rem")).SizeSmall(),
		Container(layoutTile("Medium: 64rem")).SizeMedium(),
		Container(layoutTile("Large: 80rem")).SizeLarge(),
		Container(layoutTile("Extra large: 90rem")).SizeExtraLarge(),
	).Gap(3)
}

func fluidContainer() IsComponent {
	return Container(layoutTile("Fills the width, keeping the side padding.")).Fluid()
}

func containerCenterContent() IsComponent {
	return Container(
		layoutTile("Each child is as wide as its content,"),
		layoutTile("centred."),
	).SizeSmall().CenterContent()
}
