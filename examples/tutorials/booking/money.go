package booking

import "fmt"

// Pence is an amount of money in pence, whole numbers only, so sums are
// exact.
type Pence int

// String writes the amount in pounds, such as £12.50.
func (amount Pence) String() string {
	return fmt.Sprintf("£%d.%02d", amount/100, amount%100)
}
