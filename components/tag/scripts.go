package tag

import "embed"

// scripts holds the close triggers' behaviour.
//
//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("tag", scripts)
}
