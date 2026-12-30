package blog

// Post is one article of the blog.
type Post struct {
	// Slug names the post in its address, PostAddress.
	Slug      string
	Title     string
	Published string
	Summary   string
	// Paragraphs are the body of the post, in order.
	Paragraphs []string
}
