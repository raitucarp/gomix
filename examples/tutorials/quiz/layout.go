package quiz

// layout frames every page: the quiz's name and the page.
func layout() IsComponent {
	return Container(
		Stack(
			Box(Link(Text("Night sky quiz")).Href(string(startPath))).AsHeader(),
			Box(Slot()).AsMain(),
		).Gap(10),
	).SizeMd().Component().Py(12).FontSans()
}
