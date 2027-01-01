package guestbook

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go entry.go guest_book.go draft.go names.go sign_form.go entry_list.go signing.go home_page.go sign_fragment.go layout.go routes.go cmd/guestbook/main.go
var Source embed.FS
