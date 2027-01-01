package todo

// layout frames the page with the app's name.
func layout() IsComponent {
	return Container(
		Stack(
			Box(
				Stack(LuListTodo(), Heading(Text("Tasks")).SizeLarge()).DirectionRow().Gap(2).AlignCenter(),
			).AsHeader(),
			Box(Slot()).AsMain(),
		).Gap(8),
	).SizeSm().Component().Py(12).FontSans()
}
