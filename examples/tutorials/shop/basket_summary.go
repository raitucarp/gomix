package shop

// basketSummary lists what is in the basket and its total, and holds the
// buttons to empty it and to order. Each line shows only while its
// product is in the basket (ShowsWhen); its quantity and cost, the count
// and the total follow the values as they change (Shows).
func basketSummary(basket Basket) IsComponent {
	lines := make([]IsComponent, 0, len(basket.lines))
	for _, line := range basket.lines {
		lines = append(lines, State(
			Stack(
				Stack(
					State(StyledText().AsSpan()).Shows(line.Quantity),
					StyledText(Text("× "+line.Product.Name)).AsSpan(),
				).DirectionRow().Gap(1),
				State(StyledText().ToneMuted().AsSpan()).Shows(euros(line.Cost())),
			).DirectionRow().JustifyBetween(),
		).ShowsWhen(line.Quantity.Value().IsGreaterThan(HyperScriptNumber(0))))
	}
	empty := Button(Text("Empty the basket")).VariantGhost()
	return Card(
		CardHeader(
			Stack(
				Icon(LuShoppingBasket()),
				CardTitle(Text("Your basket")),
				State(Badge().PaletteTeal()).Shows(basket.Count()),
			).DirectionRow().Gap(2).AlignCenter(),
		),
		CardBody(
			Stack(
				Stack(lines...).Gap(2),
				Stack(
					StyledText(Text("Total")).WeightSemibold(),
					State(StyledText().AsSpan().WeightSemibold()).Shows(euros(basket.Total())),
				).DirectionRow().JustifyBetween(),
				Stack(
					State(empty).OnClick(basket.Empty()...),
					Button(LuShoppingCart(), Text("Place the order")).TypeSubmit().VariantSolid().PaletteTeal(),
				).DirectionRow().JustifyBetween(),
			).Gap(4),
		),
	)
}
