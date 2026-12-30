package theming

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go theme.go brand_palette.go button.go palettes.go style.go home.go routes.go cmd/theming/main.go
var Source embed.FS
