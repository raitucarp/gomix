package site

import (
	_ "embed"
	"encoding/base64"
)

// The drawings examples show, kept as .svg files rather than as markup in
// Go strings.
var (
	//go:embed images/harbour_day.svg
	harbourDayDrawing []byte
	//go:embed images/harbour_night.svg
	harbourNightDrawing []byte
	//go:embed images/sailboat.svg
	sailboatDrawing string

	// CompassDrawing is a compass, drawn in the current text colour.
	//go:embed images/compass.svg
	CompassDrawing string
)

// The harbour drawings as data addresses, so the image examples need no
// file on a server: a static build copies no images.
var (
	// HarbourDayImage is a harbour with a lighthouse, by day.
	HarbourDayImage = svgDataAddress(harbourDayDrawing)
	// HarbourNightImage is the same harbour by night.
	HarbourNightImage = svgDataAddress(harbourNightDrawing)
)

// svgDataAddress returns an address that holds an SVG file itself.
func svgDataAddress(drawing []byte) string {
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(drawing)
}

// Sailboat is a small drawing with no fill or stroke of its own, so the
// fill and stroke utilities set them.
func Sailboat() *HtmlElement {
	drawing, err := SvgString(sailboatDrawing)
	if err != nil {
		panic("the sailboat drawing is not SVG: " + err.Error())
	}
	return drawing.Element()
}
