package expenses

import "time"

// sampleMonth is the month the documentation's previews show.
var sampleMonth = Month{Year: 2027, Month: time.January}

// sampleExpenses are the sample month's starting expenses, of a ledger
// opened at the end of January 2027.
func sampleExpenses() []Expense {
	return startingLedger(time.Date(2027, time.January, 28, 0, 0, 0, 0, time.UTC)).In(sampleMonth)
}

// sampleReport sums the sample month.
func sampleReport() Report { return NewReport(sampleMonth, sampleExpenses()) }

// SampleStatistics are the figures of the sample month.
func SampleStatistics() IsComponent { return Statistics(sampleReport()) }

// SampleCategoryChart is the sample month by category.
func SampleCategoryChart() IsComponent { return CategoryChart(sampleReport()) }

// SampleForm is the form after a refused post, with its problems.
func SampleForm() IsComponent {
	return ExpenseForm(Draft{Description: "Lunch", Amount: "twelve", AmountProblem: "Write an amount in euros, such as 12.50.", SpentProblem: "Choose the day the money was spent."})
}
