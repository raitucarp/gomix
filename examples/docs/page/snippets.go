package page

import _ "embed"

// Commands and whole programs the pages show but do not run.
var (
	//go:embed snippets/install.txt
	installCommand string
	//go:embed snippets/main.txt
	firstProgram string
	//go:embed snippets/run.txt
	runCommands string
	//go:embed snippets/alias.txt
	aliasCommand string
)
