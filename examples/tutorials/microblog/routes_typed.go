package microblog

// ProfileAddress names someone by their handle, as in /people/aiko/.
type ProfileAddress struct {
	Handle string `route:"handle"`
}

// PostAddress names a post by its number.
type PostAddress struct {
	Number int `route:"number"`
}

// MoreAddress asks for the posts older than the numbered one, everyone's
// the reader follows or, with an author, one person's.
type MoreAddress struct {
	Before int    `query:"before"`
	Author string `query:"author"`
}

// The typed routes: a profile page, and the fragments that like a post
// and load older posts.
var (
	ProfileRoute = NewRoute[ProfileAddress]("/people/{handle:[a-z0-9]+}/")
	LikeRoute    = NewRoute[PostAddress]("/fragments/posts/{number:[0-9]+}/like")
	MoreRoute    = NewRoute[MoreAddress]("/fragments/posts/older")
)

// The plain pages, and the fragment that publishes a post.
const (
	homePath    = "/"
	signUpPath  = "/sign-up/"
	signInPath  = "/sign-in/"
	signOutPath = "/sign-out/"
	publishPath = "/fragments/posts"
)

// The names of the forms' fields.
const (
	handleField   = "handle"
	nameField     = "name"
	passwordField = "password"
	textField     = "text"
)

// The identifiers of the parts of the page.
const (
	timelineAnchor = "timeline"
	composerAnchor = "composer"
	nothingAnchor  = "nothing-yet"
)

// Limits: the longest post, the shortest password, and how many posts a
// page of the timeline shows.
const (
	longestPost      = 280
	shortestPassword = 10
	pageSize         = 6
)
