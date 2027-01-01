package gallery

// Routes are the gallery's web parameters: the posters as files (Assets),
// the layout, the browser side of the components (Use) and the page.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Wayfarer Prints"),
		Assets(public),
		Layout(layout()),
		WebAddons(Use()),
		PageAt("/", PageTitle("Travel posters"), PageComponent(home)),
	}
}
