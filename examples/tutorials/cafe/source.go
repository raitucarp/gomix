package cafe

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go messages/en.json messages/id.json messages/ja.json languages.go dish.go price.go language_switcher.go site_header.go home_page.go menu_page.go layout.go routes.go cmd/cafe/main.go
var Source embed.FS
