// Package icon holds the Icons section: how icons work, and one page per
// icon set with a gallery of every icon in it. Each set has its own file,
// like the component pages; the icon lists come from icongenerator
// (zz_icons_*.go).
package icon

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/docs/site,icons/... -tidy=false
//go:generate go run ../internal/icongenerator -root ../../.. -out .
