package geomap

import "encoding/json"

// Position is a place on the earth, in degrees.
type Position struct {
	// Latitude runs from -90, the south pole, to 90, the north pole.
	Latitude float64
	// Longitude runs from -180 to 180, east of Greenwich.
	Longitude float64
}

// At is the position at latitude and longitude, in degrees.
func At(latitude, longitude float64) Position {
	return Position{Latitude: latitude, Longitude: longitude}
}

// MarshalJSON writes the position as MapLibre reads it: longitude first.
func (position Position) MarshalJSON() ([]byte, error) {
	return json.Marshal([2]float64{position.Longitude, position.Latitude})
}
