package handbook

// Routes are the handbook's web parameters: a page for each chapter, made
// from the list, the page for unknown addresses, and the sitemap at the
// site's address.
func Routes() []AppParam {
	routes := []AppParam{
		SiteAddress("https://docs.kettle.example"),
		Sitemap(),
		TitleTemplate("{title} | Kettle handbook"),
		Layout(layout()),
		WebAddons(Use()),
		NotFoundPage(PageTitle("Not found"), PageComponent(notFoundPage)),
	}
	for _, chapter := range chapters {
		routes = append(routes, PageAt(LocationPath(chapter.Path()), PageTitle(chapter.Title), PageComponent(func(*Page) IsComponent {
			return ChapterPage(chapter)
		})))
	}
	return routes
}
