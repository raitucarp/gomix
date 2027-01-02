package geomap

// description is what draw.js draws a map from.
type description struct {
	Style   string              `json:"style"`
	Centre  Position            `json:"center"`
	Zoom    Zoom                `json:"zoom"`
	Markers []markerDescription `json:"markers,omitempty"`
}

// markerDescription is a marker as draw.js reads it. Its popup is not
// here: draw.js takes it from the marker's entry in the list of places,
// where the server rendered it.
type markerDescription struct {
	Position Position `json:"position"`
	Label    string   `json:"label"`
	HasPopup bool     `json:"popup,omitempty"`
}

// DefaultStyle is the map style a map draws with until StyleAddress
// chooses another: MapLibre's own demonstration tiles, which need no key.
const DefaultStyle = "https://demotiles.maplibre.org/style.json"
