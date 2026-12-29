package datepicker

import "embed"

//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("date-picker", scripts)
}
