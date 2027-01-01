package microblog

// homePage is the reader's timeline, with the composer above it; someone
// not signed in sees everyone's posts and an invitation to join.
func homePage(page *Page) IsComponent {
	reader := sessions.Reader(page.Request())
	posts, more := feed.Page(reader, feed.Timeline(reader), 0, pageSize)
	top := IsComponent(Alert(AlertTitle(Text("Join to post, like and follow your neighbours."))).StatusInfo())
	if reader != "" {
		top = Composer("", "")
	}
	return Stack(
		siteHeader(reader),
		top,
		Timeline(TimelinePosts(posts, more, "", reader)),
	).Gap(6)
}
