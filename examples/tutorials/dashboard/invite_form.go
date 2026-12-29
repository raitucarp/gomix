package dashboard

// inviteForm invites a colleague. It is a plain HTML form: the browser
// validates the address and sends the fields to the action. Form takes no
// children of its own yet, so the fields are added to its element.
func inviteForm() IsComponent {
	form := Form().Action("/").Method(GetFormMethod).Element().Style(formStyle...)
	form.Children(
		Label(Div(
			Text("Email address"),
			HtmlInput().Type(EmailInputType).Name("email").Placeholder("colleague@example.com").Required().Element().Style(inputStyle...),
		).Element().Style(fieldStyle...)),
		Label(Div(
			Text("Role"),
			HtmlSelect(
				Option(Text("Viewer")).Value("viewer"),
				Option(Text("Editor")).Value("editor"),
				Option(Text("Administrator")).Value("administrator"),
			).Name("role").Element().Style(inputStyle...),
		).Element().Style(fieldStyle...)),
		Button(Text("Send invitation")).Type(ButtonTypeSubmit).Element().Style(buttonStyle...),
	)
	return form
}
