package guide

import _ "embed"

// The search engines guide's code and the files a site serves, which the
// page shows but does not run.
var (
	//go:embed snippets/search_site.txt
	searchSiteSnippet string
	//go:embed snippets/search_head.txt
	searchHeadSnippet string
	//go:embed snippets/search_page.txt
	searchPageSnippet string
	//go:embed snippets/search_home.txt
	searchHomeSnippet string
	//go:embed snippets/search_files.txt
	searchFilesSnippet string
	//go:embed snippets/search_cards.txt
	searchCardsSnippet string
	//go:embed snippets/search_generated.txt
	searchGeneratedSnippet string
	//go:embed snippets/search_workflow.txt
	searchWorkflowSnippet string
	//go:embed snippets/search_language_models.txt
	searchLanguageModelsSnippet string
)
