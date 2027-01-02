package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   22,
		Slug:    "security-and-speed",
		Title:   "Security and speed",
		Summary: "A Content-Security-Policy that knows what gomix writes, typed rate limits per route, and responses compressed with zstd, Brotli or gzip, precompressed in a static build.",
		Content: security,
	})
}

func security() IsComponent {
	return Content(
		Headline("Security and speed"),
		Lead("Three layers wrap every request: a Content-Security-Policy that tells the browser what the page may load, rate limits that keep one client from taking the server for itself, and compression that sends less over the wire."),

		Subheading("Content-Security-Policy"),
		Paragraph("ContentSecurity sends a policy with every page. NewContentSecurityPolicy starts from what gomix writes: its own scripts and styles, each given a nonce made for the request, the origins of the scripts and stylesheets the app loads, and, when Alpine.js is loaded, the evaluation it needs. Each directive is a method, and its sources are built from PolicySources, so no policy is a string to get wrong."),
		CodeListing(securityPolicySnippet),
		Bullets(
			"htmx is told the nonce, so the styles and scripts it adds pass too.",
			"Hash takes an element's IntegrityHash, for an inline script that never changes.",
			"ReportOnly sends the policy as Content-Security-Policy-Report-Only, to see what it would block before it blocks anything; ReportTo names where the browser reports.",
			"EmptyContentSecurityPolicy starts from nothing, for a policy you write in full.",
		),

		Subheading("Rate limits"),
		Paragraph("RateLimit is middleware that lets each client make so many requests: PerSecond, PerMinute, PerHour or PerDay, with Burst for the requests it may make at once. A request over the limit is answered with 429 Too Many Requests and says when to try again. Put it on a page, an operation, or the whole server."),
		CodeListing(securityRateLimitSnippet),
		CodeListing(securityRateHeadersSnippet),
		Bullets(
			"A client is its address unless RateLimitKeyedBy says otherwise: ForwardedClientAddress reads it behind proxies you trust, SignedInUserKey counts each user, and any function of the request will do.",
			"Every answer carries the RateLimit and RateLimit-Policy headers, so a client can slow down before it is turned away.",
			"The counts live in memory unless RateLimitStoredIn names a store shared by several servers.",
		),

		Subheading("Compression"),
		Paragraph("Compression compresses every answer worth it, in the encoding the browser prefers among zstd, Brotli and gzip. A static build writes each file compressed beside it too, at the best level, and the server sends those as they are, without compressing them again."),
		CodeListing(securityCompressionSnippet),
		Bullets(
			"An answer smaller than a kilobyte, a picture or a video that is compressed already, and an event stream are sent as they are.",
			"A range request is never compressed, since its ranges count the bytes as stored.",
		),
	)
}
