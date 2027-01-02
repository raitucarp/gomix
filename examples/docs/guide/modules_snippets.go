package guide

import _ "embed"

// The modules guide's code, shown but not run there.
var (
	//go:embed snippets/modules_define.txt
	modulesDefineSnippet string
	//go:embed snippets/modules_app.txt
	modulesAppSnippet string
	//go:embed snippets/modules_function.txt
	modulesFunctionSnippet string
)
