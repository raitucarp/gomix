package dashboard

// Routes are the dashboard's web parameters: its layout, the browser side
// of the components (Use) and htmx, the overview page, and the fragment
// htmx asks for. Fragments are served only by a running server.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Northwind"),
		Layout(layout()),
		WebAddons(Use(), HtmxAddon()),
		PageAt("/", PageTitle("Overview"), PageComponent(overview)),
		FragmentAt(activityPath, FragmentComponent(activityFragment)),
	}
}
