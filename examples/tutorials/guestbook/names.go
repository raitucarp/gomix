package guestbook

// The guestbook's addresses, the names of the form's fields, and the
// identifiers htmx swaps by, each written once.
const (
	homePath     LocationPath = "/"
	signPath     FragmentPath = "/fragments/sign"
	nameField                 = "name"
	messageField              = "message"
	entriesId                 = "entries"
)
