package addon

import "embed"

// addonQuotedSources are the addon files whose declarations the pages
// quote, so the code on a page is the code that runs it.
//
//go:embed alpine_names.go chart_live_examples.go htmx_server_examples.go three_examples.go
var addonQuotedSources embed.FS
