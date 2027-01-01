package shop

import "strconv"

// orderPage answers the form with the order as the server priced it.
func orderPage(page *Page) IsComponent {
	return OrderSummary(readOrder(page.Request()))
}

// OrderSummary says what became of the order. A problem sends the visitor
// back to the form, whose basket is still saved. An empty basket says so.
// A good order is listed with its total, and the basket saved in the
// browser is emptied as the page starts: the page makes the same values,
// under the same keys, and sets them to nothing.
func OrderSummary(order Order) IsComponent {
	back := Button(Text("Back to the shop")).VariantOutline().AsLink(string(shopPath))
	switch {
	case order.Problem != "":
		return Stack(Alert(AlertTitle(Text(order.Problem))).StatusError(), back).Gap(6).AlignStart()
	case len(order.Lines) == 0:
		return Stack(Alert(AlertTitle(Text("Your basket is empty: choose something first."))).StatusInfo(), back).Gap(6).AlignStart()
	}
	basket := NewBasket()
	return State(Stack(
		Alert(AlertTitle(Text("Thank you: your order is in. Collect it from eight tomorrow."))).StatusSuccess(),
		Receipt(order),
		back,
	).Gap(6).AlignStart()).Holds(basket.Values()...).OnStart(basket.Empty()...)
}

// Receipt lists the order's lines, each with its cost, and the total.
func Receipt(order Order) IsComponent {
	items := make([]*DataListItemComponent, 0, len(order.Lines)+1)
	for _, line := range order.Lines {
		items = append(items, DataListItem(
			DataListItemLabel(Text(strconv.Itoa(line.Quantity)+" × "+line.Product.Name)),
			DataListItemValue(Text(line.Cost.String())),
		))
	}
	items = append(items, DataListItem(DataListItemLabel(Text("Total")), DataListItemValue(Text(order.Total.String()))))
	return Card(CardBody(DataList(items...).OrientationHorizontal().Divided()))
}
