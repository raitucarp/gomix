package blog

// postPage shows the post named by the slug in the address.
func postPage(page *Page) IsComponent {
	address, err := PostRoute.Address(page)
	post, found := findPost(address.Slug)
	if err != nil || !found {
		return P(Text("There is no post at this address."))
	}
	article := Article(
		H1(Text(post.Title)).Element().Style(titleStyle...),
		P(Text(post.Published)).Element().Style(dateStyle...),
	).Element()
	for _, paragraph := range post.Paragraphs {
		article.Children(P(Text(paragraph)).Element().Style(paragraphStyle...))
	}
	return article
}
