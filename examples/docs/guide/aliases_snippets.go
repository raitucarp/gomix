package guide

import _ "embed"

// The aliases guide's commands and generated code, which the page shows
// but does not run.
var (
	//go:embed snippets/aliases_generate_line.txt
	aliasesGenerateLineSnippet string
	//go:embed snippets/aliases_run.txt
	aliasesRunSnippet string
	//go:embed snippets/aliases_flags.txt
	aliasesFlagsSnippet string
	//go:embed snippets/aliases_examples.txt
	aliasesExamplesSnippet string
	//go:embed snippets/aliases_default_scope.txt
	aliasesDefaultScopeSnippet string
	//go:embed snippets/aliases_excerpt.txt
	aliasesExcerptSnippet string
	//go:embed snippets/aliases_directive.txt
	aliasesDirectiveSnippet string
	//go:embed snippets/aliases_shortcuts_line.txt
	aliasesShortcutsLineSnippet string
	//go:embed snippets/aliases_shortcuts_excerpt.txt
	aliasesShortcutsExcerptSnippet string
	//go:embed snippets/aliases_shortcuts_flags.txt
	aliasesShortcutsFlagsSnippet string
	//go:embed snippets/aliases_generate_many.txt
	aliasesGenerateManySnippet string
	//go:embed snippets/aliases_generate_many_flags.txt
	aliasesGenerateManyFlagsSnippet string
)
