package blog

// Post is one article of the blog.
type Post struct {
	// Slug is the post's address below /posts/.
	Slug      string
	Title     string
	Published string
	Summary   string
	// Paragraphs are the body of the post, in order.
	Paragraphs []string
}
