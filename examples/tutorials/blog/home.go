package blog

// home lists every post, newest first.
func home(page *Page) IsComponent {
	list := Div().Element()
	for _, post := range posts {
		list.Children(PostCard(post))
	}
	return Div(
		H1(Text("Field Notes")).Element().Style(titleStyle...),
		P(Text("Small projects for the hands: gardening, baking and mending.")).Element().Style(dateStyle...),
		list,
	)
}

// PostCard links to a post, with its title and summary.
func PostCard(post Post) IsComponent {
	return PostRoute.Link(PostAddress{Slug: post.Slug},
		H2(Text(post.Title)).Element().Style(cardTitleStyle...),
		P(Text(post.Published+" · "+post.Summary)).Element().Style(cardTextStyle...),
	).Style(cardStyle...)
}
