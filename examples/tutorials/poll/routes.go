package poll

// Routes are the poll's web parameters: its layout, the browser side of
// the components (Use), the ballot and the results.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Show of hands"),
		Layout(layout()),
		WebAddons(Use()),
		PageAt(ballotPath, PageTitle("Vote"), PageComponent(ballotPage)),
		PageAt(resultsPath, PageTitle("Results"), PageComponent(resultsPage)),
	}
}
