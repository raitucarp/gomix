package landing

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go style.go hero.go features.go pricing.go questions.go home.go routes.go cmd/landing/main.go
var Source embed.FS
