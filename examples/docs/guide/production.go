package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   23,
		Slug:    "production",
		Title:   "Running in production",
		Summary: "Health and readiness routes, a graceful shutdown that drains sockets and streams, structured request logs, and traces and metrics through a telemetry interface.",
		Content: production,
	})
}

func production() IsComponent {
	return Content(
		Headline("Running in production"),
		Lead("A platform that runs your app asks whether it is alive and ready, and stops it to deploy a new one. gomix answers both questions, stops without cutting anyone off, and logs and traces every request."),

		Subheading("Health and readiness"),
		Paragraph("HealthAt answers whether the server runs, for a platform that restarts what stops answering. ReadinessAt answers whether it takes requests: every check you give must pass, at once and within five seconds, or the answer is 503 Service Unavailable with the checks that failed, so a load balancer sends requests elsewhere."),
		CodeListing(productionAppSnippet),

		Subheading("Stopping gracefully"),
		Paragraph("App serves until the process is asked to stop, by Ctrl+C or a SIGTERM, then stops in order: readiness turns to no, and after ShutdownDrainDelay the server takes no new request; sockets close with CloseServiceRestart, which htmx answers by connecting again, and streams end, which the browser opens again; the requests under way finish; the jobs under way finish; and the OnServerShutdown hooks run, the last given first. All of it within ShutdownTimeout, 30 seconds unless given."),
		Bullets(
			"OnServerStart hooks run before the server takes a request, in order; one that fails stops the app from starting.",
			"RunApp runs the app until a context you hold ends, and returns why it could not start or stop cleanly.",
		),
		CodeListing(productionRunAppSnippet),

		Subheading("Request logs"),
		Paragraph("RequestLog writes an entry for every request to a log/slog logger: its method, path, status, size and duration, at Info, or at Warn and Error for the answers that went wrong. Each request gets an id, sent back in X-Request-Id, or taken from the request when a proxy set one; LoggerOf gives a handler a logger that carries it."),
		CodeListing(productionLoggingSnippet),

		Subheading("Traces and metrics"),
		Paragraph("WithTelemetry sends a span and a measurement for every request and every background job to a Telemetry of your choosing: three methods, so an adapter to OpenTelemetry, or to anything else, is short, and gomix itself depends on none. StartSpan starts a span of a handler's own, and does nothing in an app without telemetry, so handlers call it freely."),
		CodeListing(productionTelemetrySnippet),
	)
}
