package dashboard

// inviteForm invites a colleague. It is a plain HTML form: the browser
// validates the address and sends the fields to the action.
func inviteForm() IsComponent {
	return HtmlForm(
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
	).Action("/").Method(GetFormMethod).Element().Style(formStyle...)
}
