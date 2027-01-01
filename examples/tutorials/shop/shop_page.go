package shop

// shopPage is the order form: a card for each product and the basket
// beside them. The form holds the basket's values, so every part inside
// it shares them, and it posts the quantities to the order page.
func shopPage(page *Page) IsComponent {
	basket := NewBasket()
	cards := make([]IsComponent, len(basket.lines))
	for index, line := range basket.lines {
		cards[index] = productCard(line)
	}
	form := Form(
		Stack(
			Heading(Text("Order for tomorrow morning")).Size2xl(),
			SimpleGrid(cards...).MinChildWidth(Rem(20)).Gap(4),
			basketSummary(basket),
		).Gap(6),
	).Action(string(orderPath)).MethodPost()
	return State(form).Holds(basket.Values()...)
}
