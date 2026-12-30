package utility

import _ "embed"

// The utility classes guide's CSS, which the page shows but does not use.
var (
	//go:embed snippets/styling_layers.txt
	stylingLayersSnippet string
)
