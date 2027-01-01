package contacts

// layout frames the page with the app's name.
func layout() IsComponent {
	return Container(
		Stack(
			Box(
				Stack(Icon(LuBookUser()), Heading(Text("Neighbours")).SizeLarge()).DirectionRow().Gap(2).AlignCenter(),
			).AsHeader(),
			Box(Slot()).AsMain(),
		).Gap(8),
	).SizeLg().Component().Py(12).FontSans()
}
