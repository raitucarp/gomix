package poll

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go choice.go ballot_box.go voter.go paths.go layout.go ballot_page.go results_page.go routes.go cmd/poll/main.go
var Source embed.FS
