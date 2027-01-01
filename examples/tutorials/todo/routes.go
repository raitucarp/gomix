package todo

// Routes are the app's web parameters: the layout, the browser side of the
// components (Use) and htmx, the page, and the three fragments. A fragment
// answers any method, so one route serves both PATCH and DELETE.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Tasks"),
		Layout(layout()),
		WebAddons(Use(), HtmxAddon()),
		PageAt(homePath, PageTitle("Today"), PageComponent(homePage)),
		FragmentAt(addPath, FragmentComponent(addFragment)),
		FragmentAt(clearPath, FragmentComponent(clearFragment)),
		FragmentAt(TaskRoute.FragmentPath(), FragmentComponent(taskFragment)),
	}
}
