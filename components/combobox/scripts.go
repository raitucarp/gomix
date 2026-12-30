package combobox

import "embed"

//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("combobox", scripts)
}
