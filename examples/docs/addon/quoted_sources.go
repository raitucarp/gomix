package addon

import "embed"

// addonQuotedSources are the addon files whose declarations the pages
// quote, so the code on a page is the code that runs it.
//
//go:embed alpine_names.go
var addonQuotedSources embed.FS
