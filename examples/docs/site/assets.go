package site

import (
	"embed"
	"io/fs"
)

// public holds the files served at the site's root, such as its icon.
//
//go:embed public
var public embed.FS

// publicFiles serves public's files at the root: public/favicon.svg at
// /favicon.svg.
func publicFiles() AppParam {
	files, err := fs.Sub(public, "public")
	if err != nil {
		panic(err)
	}
	return Assets(files)
}
