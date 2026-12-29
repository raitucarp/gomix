package guide

import _ "embed"

// Code the fonts guide shows but does not run: app setup.
var (
	//go:embed snippets/fonts_install.txt
	fontsInstallSnippet string
	//go:embed snippets/fonts_one_page.txt
	fontsOnePageSnippet string
	//go:embed snippets/fonts_quoted.txt
	fontsQuotedSnippet string
	//go:embed snippets/fonts_options.txt
	fontsOptionsSnippet string
)
