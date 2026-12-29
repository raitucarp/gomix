package guide

import _ "embed"

// Code the htmx guide shows but does not run: app setup and server code.
var (
	//go:embed snippets/htmx_load.txt
	htmxLoadSnippet string
	//go:embed snippets/htmx_server.txt
	htmxServerSnippet string
	//go:embed snippets/htmx_attributes.txt
	htmxAttributesSnippet string
)
