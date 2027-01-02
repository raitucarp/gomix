package guide

import _ "embed"

// The production guide's code, shown but not run there: this site is
// static, and these need a server.
var (
	//go:embed snippets/production_app.txt
	productionAppSnippet string
	//go:embed snippets/production_run_app.txt
	productionRunAppSnippet string
	//go:embed snippets/production_logging.txt
	productionLoggingSnippet string
	//go:embed snippets/production_telemetry.txt
	productionTelemetrySnippet string
)
