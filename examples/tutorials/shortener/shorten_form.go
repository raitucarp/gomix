package shortener

// shortenForm asks for a long link and posts it back to the same page.
// After a problem, it shows the link the reader sent with the message
// under it, so they can correct it rather than start again.
func shortenForm(submission Submission) IsComponent {
	field := Field(
		FieldLabel(Text("Long link")),
		Input().TypeUrl().Name(targetField).Value(submission.Target).Placeholder("https://example.com/a/very/long/address"),
		FieldHelperText(Text("A web address that starts with http:// or https://.")),
		If(submission.Problem != NoProblem, FieldErrorText(FieldErrorIcon(), Text(string(submission.Problem)))),
	).Required()
	if submission.Problem != NoProblem {
		field = field.Invalid()
	}
	return Form(
		field,
		Button(Text("Shorten")).TypeSubmit().VariantSolid().PaletteTeal(),
	).Action(string(homePath)).MethodPost()
}
