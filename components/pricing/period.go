package pricing

// Period is how often a price is paid, which the switch chooses between.
type Period string

const (
	// PeriodMonthly is a price paid every month.
	PeriodMonthly Period = "monthly"
	// PeriodYearly is a price paid every year.
	PeriodYearly Period = "yearly"
)
