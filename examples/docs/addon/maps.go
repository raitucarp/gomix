package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   16,
		Slug:    "maps",
		Title:   "Maps",
		Summary: "Interactive maps with MapLibre GL JS: a centre and a zoom, markers, and popups that open from them.",
		Icon:    AddonIcon("maps"),
		Content: mapsPage,
	})
}

func mapsPage() IsComponent {
	return Content(
		Headline("Maps"),
		Lead("Describe a map in Go, its centre, its zoom and its markers, and the geomap addon draws it with MapLibre GL JS: the reader can pan, zoom and open each marker's popup."),

		Subheading("Install"),
		Paragraph("The addon is a module of its own: go get github.com/raitucarp/gomix/addons/geomap, and include addons/geomap in your alias file. Its names are prefixed Map."),
		CodeListing(mapInstallSnippet),
		Paragraph("Only pages that hold a map load MapLibre, from its official CDN, pinned to MapVersion and checked against its integrity hash. Maps that htmx swaps into a page are drawn when they arrive."),

		Subheading("A first map"),
		Paragraph("MapView takes the centre, made with MapAt from a latitude and a longitude in degrees, and a zoom. A map is as wide as its container; Height sets its height in pixels, 360 unless set."),
		Example("A map of the world", mapWorld),

		Subheading("Zoom"),
		Paragraph("A zoom of 0 shows the whole earth, and each step up halves the distance across the map. MapZoomWorld, MapZoomContinent, MapZoomCountry, MapZoomRegion, MapZoomCity, MapZoomStreet and MapZoomBuilding name common areas; any number works too, such as MapZoom(6.5)."),
		Example("A continent", mapContinent),

		Subheading("Markers and popups"),
		Paragraph("MapMarker pins a label at a position; the label names the marker for screen readers. Popup gives it content, which opens from the marker. MapView takes markers after the zoom, and Marker adds more."),
		Example("Markers with popups", mapMarkers),

		Subheading("Map styles"),
		Paragraph("A map draws with MapDefaultStyle, MapLibre's own demonstration tiles, which need no key. StyleAddress draws it with any MapLibre style instead, such as one from a tile provider, whose address names its tiles."),

		Subheading("Accessibility"),
		Bullets(
			"A map is a region named by Label; \"Map\", in the page's language, unless set.",
			"Every map carries its markers as a list of places too: screen readers read it, and it shows in place of the map without JavaScript.",
			"Markers are reached with Tab and open their popups with Enter or Space.",
		),

		Subheading("Every function"),
		DataTable(
			[]string{"Function", "What it does"},
			[]string{"MapAddon()", "Installs the addon; only pages with a map load MapLibre."},
			[]string{"MapView(centre, zoom, markers...)", "A map around centre at zoom."},
			[]string{"MapAt(latitude, longitude)", "A position, in degrees."},
			[]string{"MapMarker(position, label).Popup(children...)", "A marker named label, and the popup it opens."},
			[]string{".Marker(marker)", "Adds a marker to a map."},
			[]string{".Height(pixels)", "The map's height; 360 unless set."},
			[]string{".Label(text), .LabelTranslation(phrase)", "Names the map's region."},
			[]string{".StyleAddress(address)", "Draws the map with another MapLibre style."},
		),
		ExternalLink("MapLibre GL JS documentation", "https://maplibre.org/maplibre-gl-js/docs/"),
	)
}
