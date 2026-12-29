package avatar

import "embed"

// scripts holds the pictures' failure handling.
//
//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("avatar", scripts)
}
