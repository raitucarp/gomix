// Package geomap draws interactive maps with MapLibre GL JS: a centre and
// a zoom, markers, and popups that open from them.
//
// Describe a map in Go and install the addon. Only pages that hold a map
// load MapLibre, from its official CDN, pinned to one release and checked
// against its integrity hash. Every map carries its markers as a list
// too: screen readers read it, and it shows in place of the map without
// JavaScript. Markers are reached with Tab and open their popups with
// Enter or Space.
//
//	Web(
//		MapAddon(),
//		PageAt("/", Page(
//			MapView(MapAt(-6.1754, 106.8272), MapZoomCity,
//				MapMarker(MapAt(-6.1754, 106.8272), "National Monument").
//					Popup(Text("Open daily from 08:00")),
//			).Label("Central Jakarta").Height(420),
//		)),
//	)
//
// Maps that htmx swaps into a page are drawn when they arrive.
package geomap

//gomix:alias Map

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
