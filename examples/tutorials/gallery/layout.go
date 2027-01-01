package gallery

// layout is the frame of the shop: its name, the page in the slot, and a
// line about the prints. Container caps the width and centres the page.
func layout() IsComponent {
	return Container(
		Stack(
			Box(Heading(Text("Wayfarer Prints")).SizeLarge()).AsHeader(),
			Box(Slot()).AsMain(),
			Box(StyledText(Text("Every print is made to order on matte paper, 40 by 50 centimetres.")).ToneMuted()).AsFooter(),
		).Gap(10),
	).SizeLg().Component().Py(10).FontSans()
}
