package blog

// PostAddress is the address of a post: its slug, below /posts/.
type PostAddress struct {
	Slug string `route:"slug"`
}

// PostRoute is the page of every post. The links to posts, the static
// build and the post page all go through it, so an address that does not
// fit the route fails to compile instead of making a broken link.
var PostRoute = NewRoute[PostAddress]("/posts/{slug}")

// postAddresses is the address of every post.
func postAddresses() []PostAddress {
	addresses := make([]PostAddress, len(posts))
	for index, post := range posts {
		addresses[index] = PostAddress{Slug: post.Slug}
	}
	return addresses
}
