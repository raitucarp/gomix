package button

// Type is what a button does inside a form.
type Type string

const (
	// TypeButton does nothing by itself; it is the default.
	TypeButton Type = "button"
	// TypeSubmit submits the form.
	TypeSubmit Type = "submit"
	// TypeReset resets the form's fields.
	TypeReset Type = "reset"
)
