package listbox

import "embed"

//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("listbox", scripts)
}
