package guide

import "embed"

// interactivityFiles are the Alpine data objects and stores of the
// interactivity guide, one JavaScript file each, prefixed with "guide"
// because every page of the site registers its own.
//
//go:embed interactivity
var interactivityFiles embed.FS

func init() {
	RegisterWebParameters(AlpineGlobalsEmbed(interactivityFiles))
}
