package geomap

// Zoom is how close a map looks: 0 shows the whole earth, and each step
// up halves the distance across the map.
type Zoom float64

// Zooms that show common areas.
const (
	ZoomWorld     Zoom = 1
	ZoomContinent Zoom = 3
	ZoomCountry   Zoom = 5
	ZoomRegion    Zoom = 8
	ZoomCity      Zoom = 11
	ZoomStreet    Zoom = 15
	ZoomBuilding  Zoom = 18
)
