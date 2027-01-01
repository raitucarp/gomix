package guide

import _ "embed"

// The web socket guide's code, shown but not run there: this site is
// static, and a socket needs a server.
var (
	//go:embed snippets/websocket_app.txt
	webSocketAppSnippet string
	//go:embed snippets/websocket_handler.txt
	webSocketHandlerSnippet string
	//go:embed snippets/websocket_topics.txt
	webSocketTopicsSnippet string
	//go:embed snippets/websocket_htmx_page.txt
	webSocketHtmxPageSnippet string
	//go:embed snippets/websocket_htmx_handler.txt
	webSocketHtmxHandlerSnippet string
	//go:embed snippets/websocket_remote.txt
	webSocketRemoteSnippet string
	//go:embed snippets/websocket_close.txt
	webSocketCloseSnippet string
	//go:embed snippets/websocket_options.txt
	webSocketOptionsSnippet string
	//go:embed snippets/websocket_page.txt
	webSocketPageSnippet string
	//go:embed snippets/websocket_test.txt
	webSocketTestSnippet string
)
