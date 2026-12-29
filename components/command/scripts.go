package command

import "embed"

//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("command", scripts)
}
