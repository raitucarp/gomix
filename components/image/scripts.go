package image

import "embed"

// scripts holds the behaviour that shows the fallback.
//
//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("image", scripts)
}
