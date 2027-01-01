package expenses

import (
	"net/http"
	"time"
)

// ledgerPage shows a month. A post records the expense the form sent:
// when it is good, the page shows the month it was spent in, with an empty
// form; when not, it shows the form with its problems.
func ledgerPage(page *Page) IsComponent {
	request := page.Request()
	address, _ := LedgerRoute.Address(page)
	month := parseMonth(address.Month, MonthOf(time.Now()))
	draft := Draft{Spent: time.Now().Format(dayLayout)}
	if request.Method == http.MethodPost {
		draft = readDraft(request)
		if draft.Valid() {
			ledger.Record(draft.Expense)
			month = MonthOf(draft.Expense.Spent)
			draft = Draft{Spent: draft.Spent}
		}
	}
	return MonthPage(month, ledger.In(month), draft)
}

// MonthPage is the month's page: the months around it, its figures and
// charts, the form and the expenses.
func MonthPage(month Month, expenses []Expense, draft Draft) IsComponent {
	report := NewReport(month, expenses)
	return Stack(
		monthNavigation(month),
		Statistics(report),
		SimpleGrid(Card(CardBody(CategoryChart(report))), Card(CardBody(DailyChart(report)))).MinChildWidth(Rem(20)).Gap(4),
		Card(CardHeader(CardTitle(Text("Record an expense"))), CardBody(ExpenseForm(draft))),
		expenseList(expenses),
	).Gap(8)
}
