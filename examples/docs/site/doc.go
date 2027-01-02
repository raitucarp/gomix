// Package site is the vocabulary the documentation pages are written in:
// page types, prose blocks, live examples and the site's layout. Pages
// register themselves; the app routes every registered page.
package site

//go:generate go run github.com/raitucarp/gomix/cmd/gomix messages -name SiteMessages
//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=theme,i18n,design,icons/lucide,addons/google-fonts,addons/highlight,addons/motion,addons/math,addons/chart,addons/geomap,addons/three,addons/diagram,addons/htmx,addons/router,addons/state,addons/hyperscript,addons/socialcard,schema -tidy=false
