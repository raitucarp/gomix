package markup

import _ "embed"

// The elements guide's code that the page shows but does not run.
var (
	//go:embed snippets/elements_head.txt
	elementsHeadSnippet string
)
