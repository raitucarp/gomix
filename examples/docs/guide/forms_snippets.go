package guide

import _ "embed"

// The forms guide's code, shown but not run there: this site is static,
// and forms post to a server.
var (
	//go:embed snippets/forms_struct.txt
	formsStructSnippet string
	//go:embed snippets/forms_page.txt
	formsPageSnippet string
	//go:embed snippets/forms_validate.txt
	formsValidateSnippet string
	//go:embed snippets/forms_rest.txt
	formsRestSnippet string
	//go:embed snippets/uploads_receive.txt
	uploadsReceiveSnippet string
	//go:embed snippets/uploads_progress.txt
	uploadsProgressSnippet string
)
