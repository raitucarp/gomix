package shop

// layout frames the page with the bakery's name.
func layout() IsComponent {
	return Container(
		Stack(
			Box(
				Stack(Icon(LuStore()), Heading(Text("Harbour Bakery")).SizeLarge()).DirectionRow().Gap(2).AlignCenter(),
			).AsHeader(),
			Box(Slot()).AsMain(),
			Box(StyledText(Text("Orders placed by ten in the evening are baked for the morning.")).ToneMuted()).AsFooter(),
		).Gap(8),
	).SizeMd().Component().Py(12).FontSans()
}
