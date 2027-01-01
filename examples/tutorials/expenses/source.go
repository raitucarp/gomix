package expenses

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go money.go category.go expense.go month.go ledger.go report.go statistics.go charts.go draft.go names.go expense_form.go expense_list.go month_navigation.go ledger_page.go layout.go routes.go cmd/expenses/main.go
var Source embed.FS
