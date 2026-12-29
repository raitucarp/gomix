package blog

// about says who writes the blog.
func about(page *Page) IsComponent {
	return Div(
		H1(Text("About")).Element().Style(titleStyle...),
		P(Text("Field Notes is a notebook of small projects, kept by someone who likes to make and fix things.")).Element().Style(paragraphStyle...),
	)
}
