package guide

import _ "embed"

// The sessions guide's code, shown but not run there: this site is
// static, and sessions need a server.
var (
	//go:embed snippets/sessions_cookie.txt
	sessionsCookieSnippet string
	//go:embed snippets/sessions_app.txt
	sessionsAppSnippet string
	//go:embed snippets/sessions_keys.txt
	sessionsKeysSnippet string
	//go:embed snippets/sessions_store.txt
	sessionsStoreSnippet string
	//go:embed snippets/sessions_csrf.txt
	sessionsForgerySnippet string
	//go:embed snippets/sessions_sign_in.txt
	sessionsSignInSnippet string
	//go:embed snippets/sessions_guard.txt
	sessionsGuardSnippet string
	//go:embed snippets/sessions_flash.txt
	sessionsFlashSnippet string
)
