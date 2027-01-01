package handbook

// layout frames every page with the handbook's name.
func layout() IsComponent {
	return Container(
		Stack(
			Box(
				Stack(Icon(LuBookOpen()), Link(Text("Kettle handbook")).Href(chapters[0].Path()).VariantPlain().Component().FontBold()).
					DirectionRow().Gap(2).AlignCenter(),
			).AsHeader(),
			Box(Slot()).AsMain(),
		).Gap(10),
	).SizeXl().Component().Py(12).FontSans()
}
