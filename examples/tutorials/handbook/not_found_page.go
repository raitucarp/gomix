package handbook

// notFoundPage answers an address the handbook does not have. The static
// build writes it as 404.html, which GitHub Pages shows for any address
// it cannot find.
func notFoundPage(*Page) IsComponent {
	return Stack(
		Heading(Text("This page is not in the handbook")).Size2xl(),
		StyledText(Text("It may have moved. Every chapter is listed from the start.")),
		Button(Text("Go to the start"), LuArrowRight()).AsLink(chapters[0].Path()).PaletteTeal(),
	).Gap(4).AlignStart()
}
