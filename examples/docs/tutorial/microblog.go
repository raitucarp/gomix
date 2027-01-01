package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   32,
		Slug:    "microblog",
		Title:   "Build a microblog",
		Summary: "Accounts with passwords kept safely, sessions in a cookie, posts and likes through htmx, follows, and a timeline that loads more as you read.",
		Icon:    func() IsComponent { return LuWaves() },
		Content: microblogTutorial,
	})
}

func microblogTutorial() IsComponent {
	return Content(
		Headline("Build a microblog"),
		Lead("Ripple is a place for neighbours to post short notes. People join with a handle and a password, post, like each other's posts and follow the people they want to read. This tutorial covers what that needs: passwords kept safely, sessions, changes through htmx without reloads, and a timeline that loads older posts as it is read."),
		Paragraph("The finished code is the module examples/tutorials/microblog. Its doc.go includes htmx and the Lucide icons."),
		CodeListing(SourceFile(MicroblogSource, "doc.go")),

		Subheading("1. Keep passwords safely"),
		Paragraph("A password is never kept, only a hash of it. PBKDF2, in Go's standard library, hashes it with a random salt hundreds of thousands of times, so that trying guesses against a stolen hash is slow, and two people with the same password have different hashes. Matches compares in constant time, so timing the answer tells an attacker nothing."),
		CodeListing(SourceFile(MicroblogSource, "password.go")),
		Paragraph("The directory holds the accounts. SignIn gives the same answer for an unknown handle as for a wrong password, and takes as long, so it does not reveal who has an account."),
		CodeListing(SourceExcerpt(MicroblogSource, "directory.go", "Directory.Register")),
		CodeListing(SourceExcerpt(MicroblogSource, "directory.go", "Directory.SignIn")),

		Subheading("2. Remember who is signed in"),
		Paragraph("Signing in starts a session: a random token, too long to guess, kept on the server with the handle and sent to the browser in a cookie. HttpOnly keeps scripts from reading it; SameSite Lax keeps other sites' forms from sending it, which guards every post against requests forged from elsewhere. Signing out forgets the token, so even a copy of the cookie stops working."),
		CodeListing(SourceFile(MicroblogSource, "sessions.go")),

		Subheading("3. Join and sign in"),
		Paragraph("The sign-up form checks the handle, the name and the password's length. A good account is signed in at once and sent to the timeline with a redirect; signing out takes a post, so a link alone cannot sign anyone out. PasswordInput lets the browser suggest a new password or fill in the saved one."),
		CodeListing(SourceExcerpt(MicroblogSource, "account_draft.go", "readSignUp")),
		CodeListing(SourceExcerpt(MicroblogSource, "account_pages.go", "signUpPage")),
		CodeListing(SourceExcerpt(MicroblogSource, "account_pages.go", "signInPage")),
		CodeListing(SourceExcerpt(MicroblogSource, "account_pages.go", "signOutPage")),

		Subheading("4. Posts and follows"),
		Paragraph("The feed keeps the posts and who follows whom behind a mutex. Page gives a page of posts newest first, from before a given post, with a filter for whose posts to keep; Timeline is the reader's own posts and those of the people they follow."),
		CodeListing(SourceExcerpt(MicroblogSource, "feed.go", "Feed.Page")),
		CodeListing(SourceExcerpt(MicroblogSource, "feed.go", "Feed.Timeline")),

		Subheading("5. Post without reloading"),
		Paragraph("The composer posts through htmx and puts the answer at the top of the timeline. The answer is the new post, with a fresh composer out of band, which empties the box; a refused post sends back only the composer, with the text and the problem."),
		CodeListing(SourceFile(MicroblogSource, "composer.go")),
		preview(MicroblogSampleComposer()),

		Subheading("6. Like in place"),
		Paragraph("The like button posts to its post's like fragment, and the answer, the button as it now is, replaces it. Its words for screen readers say what pressing it will do."),
		CodeListing(SourceExcerpt(MicroblogSource, "post_card.go", "LikeButton")),
		CodeListing(SourceExcerpt(MicroblogSource, "post_card.go", "likeFragment")),
		preview(MicroblogSamplePostCard()),

		Subheading("7. A timeline that loads as you read"),
		Paragraph("After a page of posts comes a marker. When it scrolls into view, HtmxRevealed asks for the posts older than the last one shown, and the answer takes the marker's place: the next page, with a new marker if more remain."),
		CodeListing(SourceExcerpt(MicroblogSource, "timeline.go", "TimelinePosts")),
		CodeListing(SourceExcerpt(MicroblogSource, "timeline.go", "moreFragment")),

		Subheading("8. Profiles"),
		Paragraph("A profile shows one person's posts, and a button to follow them or stop, which posts to the profile and is answered with a redirect back to it."),
		CodeListing(SourceExcerpt(MicroblogSource, "profile_page.go", "profilePage")),

		Subheading("9. Run it"),
		CodeListing(SourceExcerpt(MicroblogSource, "routes.go", "Routes")),
		CodeListing(SourceFile(MicroblogSource, "cmd/microblog/main.go")),
		CodeListing(microblogRunCommands),
		Paragraph("Join, post, then follow Aiko from her page and watch your timeline change. Sign out, and try to sign in with the wrong password."),
	)
}
