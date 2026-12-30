package blog

// Routes are the blog's web parameters: its title template, its layout
// and a page per address. Every post is a page of PostRoute, and Generate
// lists the posts a static build writes.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Field Notes"),
		Layout(layout()),
		PageAt("/", PageTitle("Home"), PageComponent(home)),
		PageAt("/about", PageTitle("About"), PageComponent(about)),
		PageAt(PostRoute.Path(),
			PageTitle("{slug}"),
			PageComponent(postPage),
			PostRoute.Generate(postAddresses()...),
		),
	}
}
