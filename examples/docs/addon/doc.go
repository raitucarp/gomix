// Package addon holds the Addons section: one page per addon, with live
// examples. The font catalogue comes from fontgenerator (font_catalogue.go).
package addon

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/docs/site,addons/alpinejs,addons/htmx,addons/hyperscript,addons/google-fonts,addons/modern-normalize,addons/math,addons/chart,addons/geomap,addons/three,addons/diagram,addons/markdown,addons/highlight,addons/motion,addons/router,addons/state,addons/analytics,icons/lucide -tidy=false
//go:generate go run ../internal/fontgenerator -root ../../.. -out .
