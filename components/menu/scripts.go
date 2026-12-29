package menu

import "embed"

// scripts holds the menu behaviour, gomixMenu.
//
//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("menu", scripts)
}

// menuData names the menu behaviour, defined in scripts/gomixMenu.js. It
// takes no options: it finds the trigger and the lists by their parts and
// roles.
const menuData = "gomixMenu"
