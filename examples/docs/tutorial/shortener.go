package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   15,
		Slug:    "shortener",
		Title:   "Build a URL shortener",
		Summary: "A form checked on the server, a typed route that redirects, and a link to copy or scan.",
		Icon:    func() IsComponent { return LuLink2() },
		Content: shortenerTutorial,
	})
}

func shortenerTutorial() IsComponent {
	return Content(
		Headline("Build a URL shortener"),
		Lead("Snip turns a long link into a short one. Paste a link, and it answers with a short address to copy or scan as a QR code; whoever follows the short address is sent on to the long one, and Snip counts the visit."),
		Paragraph("The finished code is the module examples/tutorials/shortener, a library package at the module root and a program in cmd/shortener. It builds on the poll tutorial, which reads a form on the server, and adds a typed route, a redirect and a form that shows its own errors."),
		CodeListing(SourceFile(ShortenerSource, "doc.go")),

		Subheading("1. A book of links"),
		Paragraph("A short link pairs a code with its target and counts its visits."),
		CodeListing(SourceFile(ShortenerSource, "short_link.go")),
		Paragraph("The book keeps the links by code, to follow them, and by target, so shortening the same link twice gives the same code. Codes count up in base 36, the ten digits and the letters a to z, starting at 1000 so they are four characters from the first."),
		CodeListing(SourceExcerpt(ShortenerSource, "link_book.go", "LinkBook")),
		CodeListing(SourceExcerpt(ShortenerSource, "link_book.go", "firstCode")),
		CodeListing(SourceExcerpt(ShortenerSource, "link_book.go", "LinkBook.Shorten")),
		CodeListing(SourceExcerpt(ShortenerSource, "link_book.go", "LinkBook.Follow")),

		Subheading("2. Check the link on the server"),
		Paragraph("The form's input has the url type, and the browser refuses anything that is not an address. But javascript:alert(1) is an address too, and a form can be sent by a script with no browser at all. A shortener that accepted it would hand that script to everyone who followed the short link, so the server checks again and accepts only web pages."),
		Paragraph("Each problem is a constant of the Problem type, and its text is the message the reader sees."),
		CodeListing(SourceExcerpt(ShortenerSource, "target.go", "Problem")),
		CodeListing(SourceExcerpt(ShortenerSource, "target.go", "checkTarget")),

		Subheading("3. A typed route for short links"),
		Paragraph("Every short link is an address below /s/. ShortAddress holds the code, and the route tag ties the field to the {code} variable of the path. The form's result, the recent links and the page that follows a link all build or read addresses through ShortRoute."),
		CodeListing(SourceFile(ShortenerSource, "short_route.go")),
		Paragraph("A short link is shared away from the page, so it needs the whole address. The request says which host the reader used; behind a proxy that serves HTTPS, the X-Forwarded-Proto header says so."),
		CodeListing(SourceExcerpt(ShortenerSource, "address.go", "shareableAddress")),

		Subheading("4. A form that shows its errors"),
		Paragraph("The home page reads the form a POST sent. Submission keeps the link as the reader typed it, and either the short link or the problem."),
		CodeListing(SourceExcerpt(ShortenerSource, "home_page.go", "Submission")),
		CodeListing(SourceExcerpt(ShortenerSource, "home_page.go", "readSubmission")),
		Paragraph("The form puts the link back in the input, so the reader can correct it. If adds the error text under the input only when there is a problem, and Invalid marks the field, which draws it in the error colour and tells screen readers the input is invalid."),
		CodeListing(SourceExcerpt(ShortenerSource, "shorten_form.go", "shortenForm")),
		preview(ShortenerShortenForm(ShortenerSubmission{Sent: true, Target: "javascript:alert(1)", Problem: ShortenerProblemNotWeb})),

		Subheading("5. Copy it or scan it"),
		Paragraph("The result is a Card. Clipboard shows the short link in a read-only input with a button that copies it, and says so when it has; QRCode draws the same address for a phone's camera. Both are drawn by the server: the QR code is an SVG in the page."),
		CodeListing(SourceExcerpt(ShortenerSource, "result_card.go", "resultCard")),
		preview(ShortenerResultCard("https://snip.example/s/1000", ShortenerShortLink{Code: "1000", Target: "https://example.com/a/very/long/address"})),

		Subheading("6. Recent links"),
		Paragraph("The recent links are a DataList, which pairs each short address with where it leads and its visits. Before any link is made, EmptyState says what will appear there."),
		CodeListing(SourceExcerpt(ShortenerSource, "recent_links.go", "recentLinks")),
		Paragraph("When reads a function only when its condition holds, so the result card is built only after a link was made."),
		CodeListing(SourceExcerpt(ShortenerSource, "home_page.go", "homePage")),

		Subheading("7. Follow a short link"),
		Paragraph("The page of the route looks the code up. For a code it knows, it returns page.Redirect(target).Temporary(): the status 307 and the Location header go out before the page is written, and the browser goes straight on, asking again next time in case the link has changed. The link the redirect shows is for a client that does not follow redirects. For any other code it answers 404 with a way back."),
		CodeListing(SourceExcerpt(ShortenerSource, "follow_page.go", "followPage")),

		Subheading("8. Run it"),
		CodeListing(SourceExcerpt(ShortenerSource, "routes.go", "Routes")),
		CodeListing(SourceFile(ShortenerSource, "cmd/shortener/main.go")),
		CodeListing(shortenerRunCommands),
		Paragraph("Shorten a link, follow the short address in a new tab, and come back: the recent links count the visit. Try javascript:alert(1) too; the server refuses it."),
	)
}
