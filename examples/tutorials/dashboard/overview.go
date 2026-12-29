package dashboard

// overview is the dashboard's start page: the stat cards, then the panels.
func overview(page *Page) IsComponent {
	cards := Div().Element().Style(statGridStyle...)
	for _, stat := range stats {
		cards.Children(StatCard(stat))
	}
	return Div(
		H1(Text("Overview")).Element().Style(headingStyle...),
		cards,
		Div(
			panel("Latest orders", ordersTable()),
			panel("Recent activity", activityPanel()),
			panel("Invite a colleague", inviteForm()),
			panel("Help", helpTopics()),
		).Element().Style(panelGridStyle...),
	)
}

// panel frames a part of the overview under a title.
func panel(title string, content IsComponent) *HtmlElement {
	return Section(
		H2(Text(title)).Element().Style(panelTitleStyle...),
		content,
	).Element().Style(panelStyle...)
}
