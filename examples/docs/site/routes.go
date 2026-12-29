package site

// Routes serves every registered page in the site's frame.
func Routes() []AppParam {
	pages := Pages()
	routes := []AppParam{
		Layout(Frame()),
		NotFoundPage(PageTitle("Page not found"), PageComponent(notFound)),
	}
	for _, documentationPage := range pages {
		routes = append(routes, PageAt(documentationPage.Path(),
			PageTitle(documentationPage.Title),
			PageComponent(func(*Page) IsComponent { return framed(pages, documentationPage) }),
		))
	}
	return routes
}
