package guide

import _ "embed"

// The icons guide's commands and code that the page shows but does not run.
var (
	//go:embed snippets/icons_install.txt
	iconsInstallSnippet string
	//go:embed snippets/icons_alias.txt
	iconsAliasSnippet string
	//go:embed snippets/icons_parameter.txt
	iconsParameterSnippet string
	//go:embed snippets/icons_glyphs.txt
	iconsGlyphsSnippet string
)
