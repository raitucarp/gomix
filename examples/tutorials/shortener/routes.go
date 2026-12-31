package shortener

// Routes are the shortener's web parameters: the layout, the browser side
// of the components (Use), the form and the route of the short links.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Snip"),
		Layout(layout()),
		WebAddons(Use()),
		PageAt(homePath, PageTitle("Shorten a link"), PageComponent(homePage)),
		PageAt(ShortRoute.Path(), PageTitle("Following a link"), PageComponent(followPage)),
	}
}
