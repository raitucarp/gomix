package markup

import (
	_ "embed"
	"encoding/base64"
)

// The drawings the media and SVG examples show, kept as .svg files rather
// than as markup in Go strings.
var (
	//go:embed elements/harbour_day.svg
	harbourDayDrawing []byte
	//go:embed elements/harbour_night.svg
	harbourNightDrawing []byte
	//go:embed elements/compass.svg
	compassDrawing string
)

// The harbour drawings as data addresses, so the image examples need no
// file on a server: a static build copies no images.
var (
	harbourDayImage   = svgDataAddress(harbourDayDrawing)
	harbourNightImage = svgDataAddress(harbourNightDrawing)
)

// svgDataAddress returns an address that holds an SVG file itself.
func svgDataAddress(drawing []byte) string {
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(drawing)
}
