package guestbook

// SignForm is the form filled with draft, for showing it elsewhere, as the
// documentation does.
func SignForm(draft Draft) IsComponent {
	return signForm(draft)
}

// CheckDraft is the draft the server makes of name and message.
func CheckDraft(name string, message string) Draft {
	return checkDraft(name, message)
}
