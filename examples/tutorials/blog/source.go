package blog

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go post.go posts.go style.go layout.go home.go post_page.go post_route.go about.go routes.go cmd/blog/main.go
var Source embed.FS
