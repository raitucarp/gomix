package microblog

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go password.go directory.go sessions.go feed.go starting_site.go routes_typed.go account_draft.go account_pages.go see_other.go post_card.go timeline.go composer.go site_header.go home_page.go profile_page.go layout.go routes.go cmd/microblog/main.go
var Source embed.FS
