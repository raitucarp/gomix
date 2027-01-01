package contacts

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go contact.go address_book.go starting_book.go routes_typed.go page_of.go search_form.go results.go contact_card.go draft.go new_contact_dialog.go change.go contacts_page.go layout.go routes.go cmd/contacts/main.go
var Source embed.FS
