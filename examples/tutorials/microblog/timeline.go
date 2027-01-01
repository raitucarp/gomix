package microblog

// TimelinePosts are a page of posts and, when older ones remain, a
// marker after them. When the marker scrolls into view (HtmxRevealed),
// htmx asks for the next page and puts it where the marker was: the
// posts, and a new marker if there are more still.
func TimelinePosts(posts []Post, more bool, author string, reader string) []IsComponent {
	cards := make([]IsComponent, 0, len(posts)+1)
	for _, post := range posts {
		cards = append(cards, PostCard(post, reader))
	}
	if more && len(posts) > 0 {
		older := MoreRoute.Href(MoreAddress{Before: posts[len(posts)-1].Number, Author: author})
		marker := StyledText(Text("Loading older posts…")).ToneMuted().SizeSmall()
		cards = append(cards, Htmx(marker).Get(older).Trigger(HtmxRevealed).Swap(HtmxSwapOuterHTML))
	}
	return cards
}

// Timeline is the list the composer adds new posts to the top of, after
// a note that is there only while the list is empty.
func Timeline(posts []IsComponent) IsComponent {
	return Stack(
		nothingYet(len(posts) == 0),
		Stack(posts...).Gap(3).Component().Id(timelineAnchor),
	).Gap(3)
}

// nothingYet says the timeline is empty, when it is; otherwise it is an
// empty box, kept so a new post can replace the note out of band.
func nothingYet(empty bool) IsComponent {
	return Box(
		If(empty, EmptyState(EmptyStateTitle(Text("Nothing here yet")), EmptyStateDescription(Text("Post something, or follow people to see their posts.")))),
	).Component().Id(nothingAnchor)
}

// moreFragment answers the marker with the next page.
func moreFragment(fragment *Fragment) IsComponent {
	reader := sessions.Reader(fragment.Request())
	address, _ := MoreRoute.Address(fragment)
	keep := feed.Timeline(reader)
	if address.Author != "" {
		keep = func(author string) bool { return author == address.Author }
	}
	posts, more := feed.Page(reader, keep, address.Before, pageSize)
	parts := []IsElement{}
	for _, part := range TimelinePosts(posts, more, address.Author, reader) {
		parts = append(parts, part.Element())
	}
	return HtmlFragment(parts...)
}
