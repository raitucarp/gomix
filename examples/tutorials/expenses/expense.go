package expenses

import "time"

// Expense is money spent: on which day, on what, in which category and
// how much.
type Expense struct {
	Spent       time.Time
	Description string
	Category    Category
	Amount      Cents
}
