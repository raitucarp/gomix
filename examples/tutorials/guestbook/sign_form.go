package guestbook

// signForm is the form, filled with draft and showing its problems. It
// works twice over: Action and MethodPost send it to the page, as any
// form; Htmx sends it to the fragment instead when htmx has loaded, and
// swaps the answer in place of the form (the target This, swapped with
// SwapOuterHTML), so the page does not reload.
func signForm(draft Draft) IsComponent {
	form := Form(
		textField("Your name", draft.NameProblem,
			Input().Name(nameField).Value(draft.Name).MaxLength(longestName).AutoComplete("nickname")),
		textField("Your message", draft.MessageProblem,
			Textarea().Name(messageField).Value(draft.Message).MaxLength(longestMessage).Rows(4)),
		Button(Text("Sign the guestbook")).TypeSubmit().VariantSolid().PaletteTeal(),
	).Action(string(homePath)).MethodPost()
	return Htmx(form).Post(string(signPath)).Target(HtmxThis).Swap(HtmxSwapOuterHTML)
}

// textField is a labelled, required field around control, marked invalid
// with problem when there is one.
func textField(label string, problem string, control IsComponent) IsComponent {
	field := Field(
		FieldLabel(Text(label)),
		control,
		If(problem != "", FieldErrorText(FieldErrorIcon(), Text(problem))),
	).Required()
	if problem != "" {
		field = field.Invalid()
	}
	return field
}
