package clipboard

import "embed"

// scripts holds the triggers' behaviour.
//
//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("clipboard", scripts)
}
