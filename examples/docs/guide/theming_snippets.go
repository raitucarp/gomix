package guide

import _ "embed"

// The theming guide's code that the page shows but does not run.
var (
	//go:embed snippets/theming_app.txt
	themingAppSnippet string
	//go:embed snippets/theming_layered.txt
	themingLayeredSnippet string
	//go:embed snippets/theming_high_contrast.txt
	themingHighContrastSnippet string
	//go:embed snippets/theming_variables.txt
	themingVariablesSnippet string
)
