package designsystem

import _ "embed"

// harbourSource is harbour.go itself, shown where the pages describe it.
//
//go:embed harbour.go
var harbourSource string

// The snippets the pages show: code that is not run on the page, and the
// token files the examples read.
var (
	//go:embed snippets/use_design_system.go.txt
	useDesignSystemSnippet string
	//go:embed snippets/apply.go.txt
	applySnippet string
	//go:embed snippets/install.go.txt
	installSnippet string
	//go:embed snippets/scale_steps.go.txt
	scaleStepsSnippet string
	//go:embed snippets/settings.go.txt
	settingsSnippet string
	//go:embed snippets/export.go.txt
	exportSnippet string
	//go:embed snippets/import.go.txt
	importSnippet string
	//go:embed snippets/resolver_file.go.txt
	resolverFileSnippet string
	//go:embed tokens/lantern.tokens.json
	lanternTokens []byte
)
