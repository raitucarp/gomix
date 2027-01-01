package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   13,
		Slug:    "poll",
		Title:   "Build a poll",
		Summary: "A native form that posts to the server, a cookie so each browser votes once, and results as bars.",
		Icon:    func() IsComponent { return LuVote() },
		Content: pollTutorial,
	})
}

func pollTutorial() IsComponent {
	return Content(
		Headline("Build a poll"),
		Lead("Show of hands asks one question: where should the spring offsite be? Readers pick an answer, vote, and see the results as bars. Voting is a plain HTML form that the server reads, so the poll works without a line of script."),
		Paragraph("The finished code is the module examples/tutorials/poll. It is set up like the blog tutorial: a library package at the module root and a program in cmd/poll. Every part of the page is a component from the catalogue, so the poll follows the theme and the reader's light or dark scheme without a style of its own."),
		CodeListing(SourceFile(PollSource, "doc.go")),

		Subheading("1. The answers"),
		Paragraph("Each answer is a constant of the Choice type, so a misspelt answer fails to compile. The ballot shows an Answer for each: its value, a name and a line about it."),
		CodeListing(SourceExcerpt(PollSource, "choice.go", "Choice")),
		CodeListing(SourceExcerpt(PollSource, "choice.go", "answers")),
		Paragraph("A form can send any value, whatever the page offered, so the server looks each one up. Anything else is not found."),
		CodeListing(SourceExcerpt(PollSource, "choice.go", "answerOf")),

		Subheading("2. Count the votes"),
		Paragraph("The ballot box keeps a count per choice. The server answers many requests at once, so a mutex guards the counts. It keeps them in memory; a real poll would use a database, and nothing outside this file would change."),
		CodeListing(SourceExcerpt(PollSource, "ballot_box.go", "BallotBox")),
		CodeListing(SourceExcerpt(PollSource, "ballot_box.go", "BallotBox.Cast")),
		CodeListing(SourceExcerpt(PollSource, "ballot_box.go", "BallotBox.Tallies")),

		Subheading("3. Addresses and a shared layout"),
		Paragraph("The two addresses and the name of the form's field are constants, used wherever a link, a form or the server needs them."),
		CodeListing(SourceFile(PollSource, "paths.go")),
		Paragraph("The layout is a Container, sized small, with a Stack of a header, the page in the Slot and a footer. Box with AsHeader, AsMain and AsFooter gives each part its landmark element. Component opens a component's style props, such as Py for the space above and below."),
		CodeListing(SourceExcerpt(PollSource, "layout.go", "layout")),

		Subheading("4. The ballot"),
		Paragraph("The ballot is a Form with a radio card per answer. The cards share one name, so the browser keeps one selected, moves between them with the arrow keys and sends the chosen value. Required makes the browser ask for a choice first; MethodPost and Action send the form to the results page."),
		CodeListing(SourceExcerpt(PollSource, "ballot_page.go", "ballot")),
		preview(PollBallot()),
		Paragraph("Try the cards above: they select like the real ballot. The button sends the form to this site, which has no poll, so voting needs the app running."),

		Subheading("5. Read the vote on the server"),
		Paragraph("A page component receives the page being served; its Request is the browser's request and its Response is where the page is written, so headers and cookies can be set before the page itself. The results page passes both to countVote, which reads the form sent with POST and says what became of the vote."),
		CodeListing(SourceExcerpt(PollSource, "results_page.go", "resultsPage")),
		CodeListing(SourceExcerpt(PollSource, "results_page.go", "Outcome")),
		CodeListing(SourceExcerpt(PollSource, "results_page.go", "countVote")),

		Subheading("6. One vote per browser"),
		Paragraph("Reloading the results page sends the form again. A cookie remembers that the browser has voted, so a second vote is not counted. HttpOnly keeps the cookie from scripts, and SameSite Lax keeps another site from voting in the reader's name."),
		CodeListing(SourceExcerpt(PollSource, "voter.go", "rememberVoter")),
		CodeListing(SourceExcerpt(PollSource, "voter.go", "hasVoted")),
		Note("A cookie stops a reload from counting twice, not a determined voter: clearing cookies votes again. A poll that matters would ask readers to sign in, as the microblog tutorial does."),

		Subheading("7. Show the results"),
		Paragraph("Match picks the alert for the outcome. A reader who only came to look matches no case and sees no message."),
		CodeListing(SourceExcerpt(PollSource, "results_page.go", "outcomeAlert")),
		Paragraph("Each answer is a Progress bar with a label and its votes. Progress is announced by screen readers with its label and value, and its maximum is the number of votes in all."),
		CodeListing(SourceExcerpt(PollSource, "results_page.go", "tallyBar")),
		CodeListing(SourceExcerpt(PollSource, "results_page.go", "results")),
		preview(PollResultsPreview()),

		Subheading("8. Run it"),
		Paragraph("Routes adds the layout, the browser side of the components, and a page for each address."),
		CodeListing(SourceExcerpt(PollSource, "routes.go", "Routes")),
		CodeListing(SourceFile(PollSource, "cmd/poll/main.go")),
		CodeListing(pollRunCommands),
		Paragraph("Vote, then reload the results: the browser asks to send the form again, and the poll says the vote was not counted. A static build writes both pages, but a static host cannot read a form, so the poll needs its server."),
	)
}
