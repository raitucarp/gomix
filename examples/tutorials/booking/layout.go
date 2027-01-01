package booking

// layout frames every page with the hall's name, linking home.
func layout() IsComponent {
	return Container(
		Stack(
			Box(
				Stack(
					Icon(LuTheater()),
					Link(Text("Riverside Hall")).Href(homePath).VariantPlain().Component().FontBold().TextLg(),
				).DirectionRow().Gap(2).AlignCenter(),
			).AsHeader(),
			Box(Slot()).AsMain(),
		).Gap(8),
	).SizeLg().Component().Py(12).FontSans()
}
