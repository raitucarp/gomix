package guestbook

// Routes are the guestbook's web parameters: the layout, the browser side
// of the components (Use) and htmx, the page, and the fragment that
// answers the form.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | The Lantern Museum"),
		Layout(layout()),
		WebAddons(Use(), HtmxAddon()),
		PageAt(homePath, PageTitle("Guestbook"), PageComponent(homePage)),
		FragmentAt(signPath, FragmentComponent(signFragment)),
	}
}
