package blog

// Routes are the blog's web parameters: its title template, its layout
// and a page per address. Each post page is generated from
// one route with a path parameter; StaticGenerationPath lists the
// addresses a static build writes.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Field Notes"),
		Layout(layout()),
		PageAt("/", PageTitle("Home"), PageComponent(home)),
		PageAt("/about", PageTitle("About"), PageComponent(about)),
		PageAt("/posts/{slug}",
			PageTitle("{slug}"),
			PageComponent(postPage),
			StaticGenerationPath(postPaths()...),
		),
	}
}

// postPaths is the address of every post.
func postPaths() []string {
	paths := make([]string, len(posts))
	for index, post := range posts {
		paths[index] = "/posts/" + post.Slug
	}
	return paths
}
