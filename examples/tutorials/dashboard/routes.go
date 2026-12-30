package dashboard

// htmxVersion is the htmx release the dashboard loads.
const htmxVersion = "2.0.7"

// Routes are the dashboard's web parameters: its layout, the browser side
// of the components (Use) and htmx, the overview page, and the fragment
// htmx asks for. Fragments are served only by a running server.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Northwind"),
		Layout(layout()),
		WebAddons(Use(), HtmxAddon(htmxVersion)),
		PageAt("/", PageTitle("Overview"), PageComponent(overview)),
		FragmentAt(activityPath, FragmentComponent(activityFragment)),
	}
}
