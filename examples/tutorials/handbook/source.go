package handbook

import "embed"

// Source is the tutorial's own code and pages, which the documentation
// quotes.
//
//go:embed doc.go chapter.go sidebar.go pager.go chapter_page.go not_found_page.go layout.go routes.go cmd/handbook/main.go content/install.md deploy/pages.yml
var Source embed.FS
