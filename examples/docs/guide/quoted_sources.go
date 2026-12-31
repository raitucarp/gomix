package guide

import "embed"

// guideQuotedSources are the guide files whose declarations the guides
// quote, so the code on a page is the code that runs it.
//
//go:embed page_theme.go theming_theme.go static_snippets.go search_engines_snippets.go translations_snippets.go
//go:embed callout.go callout_parts.go callout_recipe.go callout_size.go callout_variant.go callout_test.go
var guideQuotedSources embed.FS
