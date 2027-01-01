package expenses

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Cents is an amount of money in cents. Whole numbers keep sums exact.
type Cents int

// euro is the currency code the statistics are formatted in.
const euro = "EUR"

// String writes the amount in euros, such as €12.50.
func (amount Cents) String() string {
	return fmt.Sprintf("€%d.%02d", amount/100, amount%100)
}

// Euros is the amount in euros, for a chart or a statistic.
func (amount Cents) Euros() float64 {
	return float64(amount) / 100
}

// parseAmount reads an amount typed in euros, such as 12, 12.5 or 12.50,
// with a point or a comma before the cents.
func parseAmount(text string) (Cents, error) {
	text = strings.ReplaceAll(strings.TrimSpace(text), ",", ".")
	euros, cents, hasCents := strings.Cut(text, ".")
	if euros == "" || (hasCents && (cents == "" || len(cents) > 2)) {
		return 0, errors.New("not an amount")
	}
	whole, err := strconv.Atoi(euros)
	if err != nil || whole < 0 {
		return 0, errors.New("not an amount")
	}
	fraction := 0
	if hasCents {
		if len(cents) == 1 {
			cents += "0"
		}
		if fraction, err = strconv.Atoi(cents); err != nil || fraction < 0 {
			return 0, errors.New("not an amount")
		}
	}
	return Cents(whole*100 + fraction), nil
}
