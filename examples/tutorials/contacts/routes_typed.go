package contacts

// ContactsAddress is what the list shows: the search and the page, both in
// the query string, such as ?q=an&page=2.
type ContactsAddress struct {
	Query string `query:"q"`
	Page  int    `query:"page"`
}

// ContactsRoute is the page; ResultsRoute is the fragment that answers the
// search as it is typed. Both take the same address.
var (
	ContactsRoute = NewRoute[ContactsAddress]("/")
	ResultsRoute  = NewRoute[ContactsAddress]("/fragments/results")
)

// The names of the forms' fields.
const (
	queryField  = "q"
	nameField   = "name"
	emailField  = "email"
	phoneField  = "phone"
	deleteField = "delete"
)

// The identifiers of the parts of the page.
const (
	resultsAnchor   = "results"
	newContactPanel = "new-contact"
)

// pageSize is how many contacts a page shows.
const pageSize = 8
