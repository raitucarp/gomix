package guide

import _ "embed"

// The static generation guide's commands, files and configuration, which
// the page shows but does not run.
var (
	//go:embed snippets/static_main.txt
	staticMainSnippet string
	//go:embed snippets/static_run.txt
	staticRunSnippet string
	//go:embed snippets/static_tree.txt
	staticTreeSnippet string
	//go:embed snippets/static_paths.txt
	staticPathsSnippet string
	//go:embed snippets/static_workflow.txt
	staticWorkflowSnippet string
	//go:embed snippets/static_domain.txt
	staticDomainSnippet string
	//go:embed snippets/static_hosts.txt
	staticHostsSnippet string
)
