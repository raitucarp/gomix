package gallery

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go public_files.go poster.go posters.go layout.go favourites.go poster_card.go lightbox.go home.go routes.go cmd/gallery/main.go public/posters/harbour.svg
var Source embed.FS
