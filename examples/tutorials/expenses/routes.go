package expenses

// Routes are the app's web parameters: the layout, the browser side of the
// components (Use) and of the charts, and the page.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Pocket ledger"),
		Layout(layout()),
		WebAddons(Use(), ChartAddon()),
		PageAt(LedgerRoute.Path(), PageTitle("Spending"), PageComponent(ledgerPage)),
	}
}
