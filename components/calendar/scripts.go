package calendar

import "embed"

//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("calendar", scripts)
}
