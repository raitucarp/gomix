package guide

import _ "embed"

// The typed routes guide's code, shown but not run there: routes of an
// app with a server.
var (
	//go:embed snippets/routes_declare.txt
	routesDeclareSnippet string
	//go:embed snippets/routes_query.txt
	routesQuerySnippet string
	//go:embed snippets/routes_read.txt
	routesReadSnippet string
	//go:embed snippets/routes_redirect.txt
	routesRedirectSnippet string
	//go:embed snippets/routes_generate.txt
	routesGenerateSnippet string
	//go:embed snippets/routes_fragments.txt
	routesFragmentsSnippet string
	//go:embed snippets/routes_mismatch.txt
	routesMismatchSnippet string
)
