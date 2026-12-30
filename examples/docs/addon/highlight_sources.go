package addon

import _ "embed"

// The install snippet of the highlight page, and the code its examples
// highlight.
var (
	//go:embed snippets/highlight_install.txt
	highlightInstallSnippet string
	//go:embed snippets/highlight_server.txt
	highlightServerSource string
	//go:embed snippets/highlight_query.txt
	highlightQuerySource string
	//go:embed snippets/highlight_config.txt
	highlightConfigSource string
	//go:embed snippets/highlight_stylesheet.txt
	highlightStylesheetSource string
	//go:embed snippets/highlight_long_line.txt
	highlightLongLineSource string
)
