package shop

import "fmt"

// Cents is an amount of money in cents. Whole numbers keep sums exact,
// where amounts in floating point would drift.
type Cents int

// String writes the amount in euros, such as €5.50.
func (amount Cents) String() string {
	return fmt.Sprintf("€%d.%02d", amount/100, amount%100)
}
