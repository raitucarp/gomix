package landing

// Routes are the landing page's web parameters: the browser side of the
// accordion (Use) and the page itself.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Tidewater"),
		WebAddons(Use()),
		PageAt("/", PageTitle("Plan your week"), PageComponent(home)),
	}
}
