package code_block

import "embed"

// scripts holds the copy button's behaviour, bundled by Use.
//
//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("code-block", scripts)
}
