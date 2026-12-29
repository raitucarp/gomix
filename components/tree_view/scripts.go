package treeview

import "embed"

//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("tree-view", scripts)
}
