package shop

import (
	"net/http"
	"strconv"
	"strings"
)

// Order is what the server makes of the form: a line for each product
// ordered, the total, and what was wrong, if anything.
type Order struct {
	Lines   []OrderLine
	Total   Cents
	Problem string
}

// OrderLine is a product ordered, how many, and what they cost together.
type OrderLine struct {
	Product  Product
	Quantity int
	Cost     Cents
}

// readOrder reads the quantities the form sent and prices them. The total
// the browser showed is never sent: the server works it out again from
// its own prices, as the browser could have been told anything.
func readOrder(request *http.Request) Order {
	var order Order
	for _, product := range products {
		text := strings.TrimSpace(request.FormValue(product.Field()))
		if text == "" {
			continue
		}
		quantity, err := strconv.Atoi(text)
		if err != nil || quantity < 0 || quantity > mostOfOne {
			order.Problem = "Order between 0 and " + strconv.Itoa(mostOfOne) + " of " + product.Name + "."
			return order
		}
		if quantity == 0 {
			continue
		}
		cost := product.Price * Cents(quantity)
		order.Lines = append(order.Lines, OrderLine{Product: product, Quantity: quantity, Cost: cost})
		order.Total += cost
	}
	return order
}
