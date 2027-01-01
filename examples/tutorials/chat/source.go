package chat

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go message.go conversation.go answers.go message_view.go fragments.go support_page.go style.go routes.go cmd/chat/main.go
var Source embed.FS
