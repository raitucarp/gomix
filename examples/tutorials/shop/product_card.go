package shop

// productCard shows a product with its price and the stepper for how many
// of it to order.
func productCard(line BasketLine) IsComponent {
	product := line.Product
	return Card(
		CardHeader(
			Stack(
				Icon(product.Icon()).SizeLg(),
				Stack(
					CardTitle(Text(product.Name)),
					CardDescription(Text(product.Description)),
				).Gap(1),
			).DirectionRow().Gap(3).AlignStart(),
		),
		CardBody(
			Stack(
				StyledText(Text(product.Price.String())).WeightSemibold(),
				quantityStepper(line),
			).DirectionRow().JustifyBetween().AlignCenter(),
		),
	)
}
