package geomap

// The attributes a map's markup carries for draw.js and map.css.
const (
	// mapAttribute marks the figure that holds a map.
	mapAttribute = "data-map"
	// descriptionAttribute marks the JSON a map is drawn from.
	descriptionAttribute = "data-map-description"
	// canvasAttribute marks the element MapLibre draws in.
	canvasAttribute = "data-map-canvas"
	// placesAttribute marks the list of the map's markers.
	placesAttribute = "data-map-places"
	// placeAttribute marks one marker of the list, by its index.
	placeAttribute = "data-map-place"
	// popupAttribute marks the content a marker's popup shows.
	popupAttribute = "data-map-popup"
	// heightProperty is the CSS property that sets a map's height.
	heightProperty = "--gomix-map-height"
)
