package password_input

// AutoComplete tells the browser and password managers which password the
// field asks for.
type AutoComplete string

const (
	// CurrentPassword asks for an existing password, as on a sign-in form.
	CurrentPassword AutoComplete = "current-password"
	// NewPassword asks for a new password, so managers offer to generate one.
	NewPassword AutoComplete = "new-password"
)
