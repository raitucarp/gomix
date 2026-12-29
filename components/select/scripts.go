package selectbox

import "embed"

//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("select", scripts)
}
