package contacts

// Routes are the app's web parameters: the layout, the browser side of the
// components (Use) and htmx, the page, and the fragment of results.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Neighbours"),
		Layout(layout()),
		WebAddons(Use(), HtmxAddon()),
		PageAt(ContactsRoute.Path(), PageTitle("Contacts"), PageComponent(contactsPage)),
		FragmentAt(ResultsRoute.FragmentPath(), FragmentComponent(resultsFragment)),
	}
}
