package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   21,
		Slug:    "forms-and-uploads",
		Title:   "Forms and uploads",
		Summary: "Forms read into structs and checked by their tags, with what is wrong drawn under each field in the page's language, and files streamed to disk within typed limits, with a progress bar.",
		Content: forms,
	})
}

func forms() IsComponent {
	return Content(
		Headline("Forms and uploads"),
		Lead("A form is read into a struct, checked by the rules its fields' tags name, and, when something is wrong, drawn again with each message under its field, in the page's language. Files stream to disk as they arrive, within the limits you set, and a progress bar shows how far they have come."),

		Subheading("Rules in tags"),
		Paragraph("A field's form tag names the form field it holds, and its validate tag the rules its value must pass, separated by commas. The validation package checks them, and says each failure in the 40 languages gomix ships."),
		CodeListing(formsStructSnippet),
		Bullets(
			"required needs a value: text that is not only spaces, a number other than zero, true, or at least one item.",
			"minimum and maximum bound a number; minimum-length and maximum-length bound the characters of text or the items of a list.",
			"email takes a bare address, web-address an http or https one, one-of the values given, separated by spaces, and pattern a regular expression the whole value must match: it comes last, since it may hold commas.",
			"same-as needs the value of another field, by its Go name, such as a password typed twice.",
			"A field left empty passes every rule but required, so an optional field is checked only when given.",
			"A rule that does not exist, or does not fit its field, panics at the first check: it is a mistake in the program, not in what was sent.",
		),

		Subheading("Forms on pages"),
		Paragraph("BindForm reads what a page's form posted into the struct and checks it, and gives the form as read, to fill the page again, with what failed, or nil. A Field's ValidationErrors finds the failure of its control's name, marks the field invalid and shows the message under the control."),
		CodeListing(formsPageSnippet),

		Subheading("Checks of your own"),
		Paragraph("A struct with a Validate method is checked by it once its tags pass, for what one field cannot say alone. Fail names the field and the phrase to show; return Errors through Err, since an empty Errors is still an error that is not nil."),
		CodeListing(formsValidateSnippet),

		Subheading("REST bodies"),
		Paragraph("An operation's body, JSON or form, is checked the same way before the handler runs, and a body that fails is answered with 422 Unprocessable Content, each field's message in the language the client's Accept-Language asks for."),
		CodeListing(formsRestSnippet),

		Subheading("Uploads"),
		Paragraph("ReceiveUploads streams a form's files into temporary files under an UploadPolicy: how many files, how large each and all together, and which media types. A file's type is read from its own first bytes, not from its name or the type the browser claims, so a script named photo.png is turned down. A refused upload is a Problem with the fitting status, and the files you do not move with MoveTo are removed when the request ends."),
		CodeListing(uploadsReceiveSnippet),
		Bullets(
			"Text only shows that it is text, so a file that reads as text takes the type the browser claims when that is a kind of text too: SVG, JSON or CSV.",
			"Name a file you keep yourself: the browser's name is anyone's choice.",
			"An SVG picture may hold scripts; serve it from another domain, or as an attachment, if anyone may upload one.",
		),

		Subheading("Progress"),
		Paragraph("UploadProgress reports what has arrived of each upload on an event stream, and a FileUpload with Progress follows it while its form submits, filling a progress bar. Without its script, the form submits as ever."),
		CodeListing(uploadsProgressSnippet),
	)
}
