package shop

// Routes are the shop's web parameters: the layout, the browser side of
// the components (Use) and of state, and the two pages.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Harbour Bakery"),
		Layout(layout()),
		WebAddons(Use(), StateAddon()),
		PageAt(shopPath, PageTitle("Order"), PageComponent(shopPage)),
		PageAt(orderPath, PageTitle("Your order"), PageComponent(orderPage)),
	}
}
