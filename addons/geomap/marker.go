package geomap

import "github.com/raitucarp/gomix/components"

// MarkerComponent is a marker: a pin at a position, named for screen
// readers, with an optional popup.
type MarkerComponent struct {
	position Position
	label    string
	popup    []components.IsComponent
}

// Marker pins label at position. The label names the marker for screen
// readers and heads its entry in the map's list of places.
func Marker(position Position, label string) *MarkerComponent {
	return &MarkerComponent{position: position, label: label}
}

// Popup shows children in a popup that the marker opens and closes.
func (marker *MarkerComponent) Popup(children ...components.IsComponent) *MarkerComponent {
	marker.popup = append(marker.popup, children...)
	return marker
}
