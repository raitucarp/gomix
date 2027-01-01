package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   22,
		Slug:    "shop",
		Title:   "Build a shop cart",
		Summary: "A basket kept in the browser with the state addon: quantities saved between visits, a total that follows every change, and an order the server prices again.",
		Icon:    func() IsComponent { return LuShoppingBasket() },
		Content: shopTutorial,
	})
}

func shopTutorial() IsComponent {
	return Content(
		Headline("Build a shop cart"),
		Lead("Harbour Bakery takes orders for the next morning. Visitors choose how many of each thing they want; the basket counts them and adds up the total as they go, and it is still there if they close the tab and come back. When they order, the server prices the order again and thanks them."),
		Paragraph("The basket lives in the browser, written in Go with the state addon: values kept on the page, and reactions that change the page as they change. The finished code is the module examples/tutorials/shop. Its doc.go includes the state and hyperscript addons, so State, its values prefixed State, and hyperscript's names prefixed HyperScript are among the aliases."),
		CodeListing(SourceFile(ShopSource, "doc.go")),

		Subheading("1. Products and money"),
		Paragraph("Money is a whole number of cents, so sums stay exact. String writes it in euros."),
		CodeListing(SourceFile(ShopSource, "money.go")),
		Paragraph("A product has a slug, which names its form field and the key its quantity is saved under in the browser."),
		CodeListing(SourceFile(ShopSource, "product.go")),
		CodeListing(SourceFile(ShopSource, "names.go")),

		Subheading("2. A basket of values"),
		Paragraph("The basket is a Number for each product, starting at nothing. SavedInBrowser keeps it in the browser's local storage under the product's key: the server writes the starting value, the page reads the saved one as it starts, and every change is written back. So the basket outlives the visit, and every tab of the shop shares it."),
		CodeListing(SourceExcerpt(ShopSource, "basket.go", "Basket")),
		CodeListing(SourceExcerpt(ShopSource, "basket.go", "BasketLine")),
		CodeListing(SourceExcerpt(ShopSource, "basket.go", "NewBasket")),
		Paragraph("The count and the total are worked out in the browser. A value's Value is a hyperscript expression, so Plus, Times and DividedBy build sums from it in Go, and As with ConversionFixed writes a number with two decimals. Nothing is typed as text but the euro sign."),
		CodeListing(SourceExcerpt(ShopSource, "basket.go", "Basket.Count")),
		CodeListing(SourceExcerpt(ShopSource, "basket.go", "BasketLine.Cost")),
		CodeListing(SourceExcerpt(ShopSource, "basket.go", "Basket.Total")),
		CodeListing(SourceExcerpt(ShopSource, "basket.go", "euros")),
		CodeListing(SourceExcerpt(ShopSource, "basket.go", "Basket.Empty")),

		Subheading("3. A field and two buttons"),
		Paragraph("Each product's quantity is a real number field, named for the product, so the form works without script. Binds keeps the field and the value in step both ways: typing changes the value, and the value changes the field. The buttons change the value on a click, and If keeps it between nothing and the most one order takes."),
		CodeListing(SourceExcerpt(ShopSource, "quantity_stepper.go", "quantityStepper")),
		CodeListing(SourceExcerpt(ShopSource, "product_card.go", "productCard")),

		Subheading("4. The basket"),
		Paragraph("The basket shows a line for each product in it. ShowsWhen hides a line while its quantity is nothing; Shows keeps an element's text equal to an expression, so the quantities, the costs, the count and the total follow every change. The button to empty the basket sets every value back to nothing."),
		CodeListing(SourceExcerpt(ShopSource, "basket_summary.go", "basketSummary")),

		Subheading("5. The page holds the values"),
		Paragraph("Values belong to the component that holds them, and everything inside it shares them. The form holds the basket, so the cards and the basket inside it read and change the same values. It posts the quantities to the order page."),
		CodeListing(SourceExcerpt(ShopSource, "shop_page.go", "shopPage")),

		Subheading("6. The server prices the order"),
		Paragraph("The form sends quantities, never prices or a total: anyone can send a form, so the server prices the order from its own list and checks every quantity."),
		CodeListing(SourceExcerpt(ShopSource, "order.go", "Order")),
		CodeListing(SourceExcerpt(ShopSource, "order.go", "readOrder")),
		Paragraph("The order page thanks the visitor with a receipt. It also empties the saved basket: it makes the same values, saved under the same keys, and OnStart sets them to nothing as the page starts."),
		CodeListing(SourceExcerpt(ShopSource, "order_page.go", "OrderSummary")),
		CodeListing(SourceExcerpt(ShopSource, "order_page.go", "Receipt")),
		preview(ShopSampleReceipt()),

		Subheading("7. Run it"),
		Paragraph("Routes adds the state addon, which loads hyperscript, to every page."),
		CodeListing(SourceExcerpt(ShopSource, "routes.go", "Routes")),
		CodeListing(SourceFile(ShopSource, "cmd/shop/main.go")),
		CodeListing(shopRunCommands),
		Paragraph("Put a few things in the basket and watch the total, then reload the page: the basket is as you left it. Order, and go back to the shop: the basket is empty again."),
	)
}
