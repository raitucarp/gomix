package form

// Method is how a form sends its fields.
type Method string

const (
	// Get sends the fields in the address, for searches and filters: the
	// browser's default.
	Get Method = "get"
	// Post sends the fields in the request body, for anything that
	// changes data.
	Post Method = "post"
	// Dialog closes the dialog the form is in, sending nothing.
	Dialog Method = "dialog"
)
