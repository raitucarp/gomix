package addon

import "embed"

// alpineFiles are the Alpine data objects, stores and bind objects of the
// Alpine page's examples, one JavaScript file each. Their names start with
// "addon", because every page of the site registers its own.
//
//go:embed alpine
var alpineFiles embed.FS

func init() {
	RegisterWebParameters(AlpineGlobalsEmbed(alpineFiles))
}
