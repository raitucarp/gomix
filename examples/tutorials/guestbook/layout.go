package guestbook

// layout frames the page with the museum's name.
func layout() IsComponent {
	return Container(
		Stack(
			Box(Heading(Text("The Lantern Museum")).SizeLarge()).AsHeader(),
			Box(Slot()).AsMain(),
			Box(StyledText(Text("Open every day from ten until six.")).ToneMuted()).AsFooter(),
		).Gap(10),
	).SizeMd().Component().Py(12).FontSans()
}
