package guide

import _ "embed"

// The translations guide's code and files, which the page shows but does
// not run.
var (
	//go:embed snippets/translations_catalog.txt
	translationsCatalogSnippet string
	//go:embed snippets/translations_generate.txt
	translationsGenerateSnippet string
	//go:embed snippets/translations_generated.txt
	translationsGeneratedSnippet string
	//go:embed snippets/translations_use.txt
	translationsUseSnippet string
	//go:embed snippets/translations_site.txt
	translationsSiteSnippet string
	//go:embed snippets/translations_some_languages.txt
	translationsSomeLanguagesSnippet string
	//go:embed snippets/translations_switcher.txt
	translationsSwitcherSnippet string
	//go:embed snippets/translations_head.txt
	translationsHeadSnippet string
	//go:embed snippets/translations_test.txt
	translationsTestSnippet string
)
