package guide

import _ "embed"

// The REST API guide's code, shown but not run there: this site is static,
// and an API answers requests as they come.
var (
	//go:embed snippets/rest_api_app.txt
	restAPIAppSnippet string
	//go:embed snippets/rest_api_handler.txt
	restAPIHandlerSnippet string
	//go:embed snippets/rest_api_body.txt
	restAPIBodySnippet string
	//go:embed snippets/rest_api_responses.txt
	restAPIResponsesSnippet string
	//go:embed snippets/rest_api_problem.txt
	restAPIProblemSnippet string
	//go:embed snippets/rest_api_request.txt
	restAPIRequestSnippet string
	//go:embed snippets/rest_api_test.txt
	restAPITestSnippet string
	//go:embed snippets/rest_api_server.txt
	restAPIServerSnippet string
	//go:embed snippets/rest_api_group.txt
	restAPIGroupSnippet string
	//go:embed snippets/rest_api_formats.txt
	restAPIFormatsSnippet string
	//go:embed snippets/rest_api_options.txt
	restAPIOptionsSnippet string
	//go:embed snippets/rest_api_openapi.txt
	restAPIOpenAPISnippet string
)
