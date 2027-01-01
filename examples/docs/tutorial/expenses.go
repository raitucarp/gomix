package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   23,
		Slug:    "expenses",
		Title:   "Build an expense tracker",
		Summary: "Record expenses through a checked form, keep money in cents, and sum a month on the server into statistics and charts, with a typed address for each month.",
		Icon:    func() IsComponent { return LuWallet() },
		Content: expensesTutorial,
	})
}

func expensesTutorial() IsComponent {
	return Content(
		Headline("Build an expense tracker"),
		Lead("A pocket ledger: write down what you spend, and see each month at a glance, as figures and as charts. The server does all the sums, and every page, charts included, reads without script."),
		Paragraph("The finished code is the module examples/tutorials/expenses. Its doc.go includes the chart addon, so ChartAddon and the charts, prefixed Chart, are among the aliases. The chart addon is a module of its own: go.mod requires it beside gomix."),
		CodeListing(SourceFile(ExpensesSource, "doc.go")),

		Subheading("1. Money, categories and expenses"),
		Paragraph("Money is a whole number of cents, so sums stay exact. parseAmount reads what people type, with a point or a comma before the cents, and refuses anything else."),
		CodeListing(SourceFile(ExpensesSource, "money.go")),
		Paragraph("Categories are constants of their own type, so a category is never a string typed by hand."),
		CodeListing(SourceFile(ExpensesSource, "category.go")),
		CodeListing(SourceFile(ExpensesSource, "expense.go")),

		Subheading("2. Months"),
		Paragraph("A month knows how it is written in an address and in a heading, how long it is, and the months around it, across the turn of a year."),
		CodeListing(SourceFile(ExpensesSource, "month.go")),
		Paragraph("The page has one route, and the month is in its query string. Href writes the address of any month, and Address reads it back."),
		CodeListing(SourceFile(ExpensesSource, "names.go")),

		Subheading("3. The ledger and the report"),
		Paragraph("The ledger keeps every expense behind a mutex and hands out a month's, the latest first."),
		CodeListing(SourceExcerpt(ExpensesSource, "ledger.go", "Ledger")),
		CodeListing(SourceExcerpt(ExpensesSource, "ledger.go", "Ledger.In")),
		Paragraph("A report sums a month once, on the server: the total, each category, each day, and the category that took the most."),
		CodeListing(SourceFile(ExpensesSource, "report.go")),

		Subheading("4. Figures at a glance"),
		Paragraph("Statistic shows a label and a value. The value is a number, formatted on the server: Currency writes the total in euros, with its sign and grouping. StatisticValueText shows words instead."),
		CodeListing(SourceExcerpt(ExpensesSource, "statistics.go", "Statistics")),
		preview(ExpensesSampleStatistics()),

		Subheading("5. Charts"),
		Paragraph("A chart is described in Go: its labels and its series, each with a hue of the theme's palette. Only pages that hold a chart load Chart.js, and each chart carries its numbers as a table too, which screen readers read and which shows in its place without script. Prefix writes the euro sign on the axis."),
		CodeListing(SourceExcerpt(ExpensesSource, "charts.go", "CategoryChart")),
		preview(ExpensesSampleCategoryChart()),
		CodeListing(SourceExcerpt(ExpensesSource, "charts.go", "DailyChart")),

		Subheading("6. Record an expense"),
		Paragraph("The form posts to the page itself. The amount is plain text, so a comma works as well as a point; the day is a date field; the category is a NativeSelect of the categories."),
		CodeListing(SourceExcerpt(ExpensesSource, "expense_form.go", "ExpenseForm")),
		preview(ExpensesSampleForm()),
		Paragraph("The server checks every field and keeps what was typed, so a refused form comes back as it was, with a problem beside each bad field."),
		CodeListing(SourceExcerpt(ExpensesSource, "draft.go", "Draft")),
		CodeListing(SourceExcerpt(ExpensesSource, "draft.go", "readDraft")),

		Subheading("7. The page"),
		Paragraph("The page reads its month from the route, records a posted expense, and shows the month the expense was spent in."),
		CodeListing(SourceExcerpt(ExpensesSource, "ledger_page.go", "ledgerPage")),
		CodeListing(SourceExcerpt(ExpensesSource, "ledger_page.go", "MonthPage")),
		Paragraph("The months around it are links, each written by the route, and the expenses are a list, each with its day, category and amount."),
		CodeListing(SourceExcerpt(ExpensesSource, "month_navigation.go", "monthNavigation")),
		CodeListing(SourceExcerpt(ExpensesSource, "expense_list.go", "expenseList")),

		Subheading("8. Run it"),
		Paragraph("Routes adds the chart addon to the page."),
		CodeListing(SourceExcerpt(ExpensesSource, "routes.go", "Routes")),
		CodeListing(SourceFile(ExpensesSource, "cmd/expenses/main.go")),
		CodeListing(expensesRunCommands),
		Paragraph("Go back a month to see the starting expenses, record one with a comma in its amount, and watch the figures and both charts change. Then turn script off: the charts become tables, and everything else works the same."),
	)
}
