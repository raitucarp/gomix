package dashboard

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go data.go style.go layout.go stat_card.go orders_table.go invite_form.go help.go activity.go activity_recipe.go overview.go routes.go cmd/dashboard/main.go
var Source embed.FS
