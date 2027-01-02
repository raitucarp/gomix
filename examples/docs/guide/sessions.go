package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   20,
		Slug:    "sessions",
		Title:   "Sessions and sign-in",
		Summary: "Cookies built from typed parts, sessions read through typed keys, forms guarded against forgery, passwords hashed with argon2id, pages only the signed in see, and messages for the next page.",
		Content: sessions,
	})
}

func sessions() IsComponent {
	return Content(
		Headline("Sessions and sign-in"),
		Lead("A page remembers a visitor between requests through a session: a signed cookie by default, or a store of your own. On top of it gomix signs visitors in and out, guards the pages that need them, checks that a form was sent from your own pages, and leaves a message for the page that comes next."),

		Subheading("Cookies"),
		Paragraph("Cookie builds a response cookie from named parts rather than a struct of strings and numbers: MaximumAge takes a duration, and SameSiteStrict, SameSiteLax and SameSiteNone say what they mean. Its path is / unless given. Write sets it on a response, and a REST answer takes one with SetCookie."),
		CodeListing(sessionsCookieSnippet),
		Bullets(
			"SameSiteNone makes the cookie Secure as well, since browsers refuse it otherwise.",
			"Expire tells the browser to forget the cookie.",
		),

		Subheading("Sessions"),
		Paragraph("Sessions keeps a session for every visitor, in a cookie signed with HMAC-SHA256 and, with SessionEncrypted, sealed with AES-GCM, so the visitor can neither read nor change it. Give it secrets of at least 32 bytes from your configuration: the first signs, and every one still opens, so a new secret goes first and an old one stays until its cookies have expired."),
		CodeListing(sessionsAppSnippet),
		Paragraph("A session holds values under typed keys. NewSessionKey names a key once, with the type of what it holds, and Get, Put, Take and Remove read and change it from any page, fragment, operation, socket or stream."),
		CodeListing(sessionsKeysSnippet),
		Bullets(
			"A session is saved only when it changed, and loaded only when a handler reads it.",
			"Take reads a value and removes it, for what is shown once.",
			"Without secrets, Sessions makes one up and says so in the log: sessions then end when the server restarts.",
			"A cookie holds about 4 KB; more goes in a store.",
		),

		Subheading("Stores"),
		Paragraph("A session too large for a cookie, or one you must end from the server, lives in a store, and the cookie holds only its token. NewMemorySessionStore keeps sessions in memory, for one server; a store of your own, in a database or a cache, needs three methods."),
		CodeListing(sessionsStoreSnippet),

		Subheading("Forgery protection"),
		Paragraph("Another site can make a visitor's browser post a form to yours, with the visitor's cookies. CSRFProtection stops it: every form a page posts gets a hidden token field, which no other site can read, and every form post without the matching token is turned down with 403 Forbidden, before any handler runs. htmx requests carry the token in a header, set on the page's body, and JSON requests pass, since a browser does not send them from another site without asking."),
		CodeListing(sessionsForgerySnippet),
		Bullets(
			"GET, HEAD and OPTIONS are never checked: they must not change anything.",
			"PageSkipsCSRFCheck, FragmentSkipsCSRFCheck and OperationSkipsCSRFCheck let one route through, and CSRFExemptPaths a path, such as a webhook that another service posts to.",
			"CSRFTokenOf gives the token, for a form a script builds.",
		),

		Subheading("Passwords and signing in"),
		Paragraph("HashPassword hashes a password with argon2id at the cost OWASP recommends, into a PasswordHash that records its own cost and salt; Matches checks a password against it in constant time, and NeedsRehash says when a hash is weaker than the cost you now use. SignIn records who is signed in and gives the session a new token, so a token known before cannot follow the visitor in. SignOut ends the session, and SignedInUser says who is signed in."),
		CodeListing(sessionsSignInSnippet),

		Subheading("Guarding pages"),
		Paragraph("RequireUser lets through only visitors who are signed in. A page request without one is sent to the sign-in page, with the address it wanted in the next query, which NextAddress reads back, safely: only an address on the same site is followed. An htmx or REST request is answered with 401 Unauthorized instead. RequireUserWhere also asks whether this user may pass, and answers 403 Forbidden when not."),
		CodeListing(sessionsGuardSnippet),

		Subheading("Flash messages"),
		Paragraph("A page that saves a form usually sends the browser on to another, and the message about what happened must follow it. Flash leaves one in the session, with its level, as text or as a phrase said in the next page's language; FlashAlerts, put in a layout, draws the messages waiting as alerts, and they are gone once shown."),
		CodeListing(sessionsFlashSnippet),
	)
}
