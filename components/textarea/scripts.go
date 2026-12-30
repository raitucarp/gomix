package textarea

import "embed"

// scripts holds the autoresize fallback for browsers without CSS
// field-sizing.
//
//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("textarea", scripts)
}

// autoresizeAttribute marks a textarea the fallback script resizes.
const autoresizeAttribute = "data-autoresize"
