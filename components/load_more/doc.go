// Package load_more loads the next part of a list at its end: a "Load
// more" link, or infinite scroll that loads as the reader reaches it.
//
// Without JavaScript the link is a plain link to the next page. With htmx
// on the page it fetches that page and puts what the server sends in its
// own place: the next items, followed by another Root for the page after,
// or End when nothing is left.
//
//	Ul(
//		Li(Text("First post")),
//		Li(Text("Second post")),
//		load_more.Root("/posts?page=2").Infinite().ListItem(),
//	)
//
// The route answers an htmx request (Requested) with the items alone:
//
//	if load_more.Requested(request) {
//		return Fragment(items..., load_more.Root(next).Loaded(len(items)).ListItem())
//	}
package load_more

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
