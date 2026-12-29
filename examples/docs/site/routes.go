package site

// Routes serves every registered page and subpage in the site's frame,
// with the web parameters pages registered.
func Routes() []AppParam {
	pages := Pages()
	routes := []AppParam{
		Layout(Frame()),
		NotFoundPage(PageTitle("Page not found"), PageComponent(notFound)),
	}
	for _, documentationPage := range append(append([]DocumentationPage{}, pages...), subpages...) {
		parameters := []AppParam{
			PageTitle(documentationPage.Title),
			PageComponent(func(*Page) IsComponent { return framed(pages, documentationPage) }),
		}
		routes = append(routes, PageAt(documentationPage.Path(), append(parameters, documentationPage.Parameters...)...))
	}
	return append(routes, webParameters...)
}
