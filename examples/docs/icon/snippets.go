package icon

import _ "embed"

// Commands and code the Icons pages show but do not run.
var (
	//go:embed snippets/install.txt
	installCommand string
	//go:embed snippets/alias.txt
	aliasLine string
	//go:embed snippets/usage.txt
	iconUsage string
	//go:embed snippets/replace_glyph.txt
	replaceGlyphs string
)
