package guide

import "embed"

// interactivityQuotedSources are the files the interactivity, htmx and
// fonts guides quote, so the code on those pages is the code that runs
// them.
//
//go:embed interactivity_names.go interactivity_scripts.go interactive_recipe.go htmx_names.go
var interactivityQuotedSources embed.FS
