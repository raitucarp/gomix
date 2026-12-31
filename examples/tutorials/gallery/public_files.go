package gallery

import "embed"

// public holds the files the gallery serves as they are: the posters. The
// embed directive copies them into the program when it is built, so the
// program is the whole site and needs no folder beside it.
//
//go:embed public
var public embed.FS
