package dateinput

import "embed"

//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("date-input", scripts)
}
