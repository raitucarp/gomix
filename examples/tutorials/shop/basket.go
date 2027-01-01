package shop

// Basket is how many of each product the visitor wants: a number kept on
// the page for each product, saved in the browser so the basket outlives
// the visit.
type Basket struct {
	lines []BasketLine
}

// BasketLine is a product and the number of it in the basket.
type BasketLine struct {
	Product  Product
	Quantity *StateNumberValue
}

// NewBasket makes a value for each product, starting at nothing. The
// server writes that starting value; the browser then reads the saved
// one, under the product's key, as the page starts.
func NewBasket() Basket {
	lines := make([]BasketLine, len(products))
	for index, product := range products {
		lines[index] = BasketLine{Product: product, Quantity: StateNumber(0).SavedInBrowser(product.storageKey())}
	}
	return Basket{lines: lines}
}

// Values are the basket's values, for the component that holds them.
func (basket Basket) Values() []StateValue {
	values := make([]StateValue, len(basket.lines))
	for index, line := range basket.lines {
		values[index] = line.Quantity
	}
	return values
}

// Count is the number of things in the basket, as the browser works it
// out.
func (basket Basket) Count() HyperScriptValue {
	count := HyperScriptNumber(0)
	for _, line := range basket.lines {
		count = count.Plus(line.Quantity.Value())
	}
	return count
}

// Cost is what the line costs, as the browser works it out: the quantity
// times the price in cents.
func (line BasketLine) Cost() HyperScriptValue {
	return line.Quantity.Value().Times(HyperScriptNumber(float64(line.Product.Price)))
}

// Total is the basket's price, the lines' costs added up.
func (basket Basket) Total() HyperScriptValue {
	cents := HyperScriptNumber(0)
	for _, line := range basket.lines {
		cents = cents.Plus(line.Cost())
	}
	return cents
}

// euros writes an amount in cents as the browser shows it, such as €5.50:
// divided by a hundred, with two decimals, after the euro sign.
func euros(cents HyperScriptValue) HyperScriptValue {
	return HyperScriptWords("€").Plus(cents.DividedBy(HyperScriptNumber(100)).As(HyperScriptConversionFixed(2)))
}

// Empty sets every quantity back to nothing.
func (basket Basket) Empty() []HyperScriptCommand {
	commands := make([]HyperScriptCommand, len(basket.lines))
	for index, line := range basket.lines {
		commands[index] = line.Quantity.Set(0)
	}
	return commands
}
