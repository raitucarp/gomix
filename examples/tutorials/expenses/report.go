package expenses

// Report is a month's spending worked out on the server: the total, what
// each category and each day came to, and the largest category.
type Report struct {
	Month      Month
	Count      int
	Total      Cents
	ByCategory map[Category]Cents
	ByDay      []Cents
	Largest    Category
}

// NewReport sums the month's expenses.
func NewReport(month Month, expenses []Expense) Report {
	report := Report{Month: month, ByCategory: map[Category]Cents{}, ByDay: make([]Cents, month.Days())}
	for _, expense := range expenses {
		report.Count++
		report.Total += expense.Amount
		report.ByCategory[expense.Category] += expense.Amount
		report.ByDay[expense.Spent.Day()-1] += expense.Amount
	}
	for _, category := range categories {
		if report.ByCategory[category] > report.ByCategory[report.Largest] {
			report.Largest = category
		}
	}
	return report
}
