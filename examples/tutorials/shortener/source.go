package shortener

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go short_link.go link_book.go target.go short_route.go address.go layout.go shorten_form.go result_card.go recent_links.go home_page.go follow_page.go routes.go cmd/shortener/main.go
var Source embed.FS
