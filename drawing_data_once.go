package gomix

import "github.com/raitucarp/gomix/internal/boundedcache"

// drawingDataLimit is how many bytes of drawings, with their data
// addresses, drawingDataOnce remembers in each of its two generations:
// far more than the distinct drawings of the docs, while a server drawing
// new ones on every request keeps no more than twice as much.
const drawingDataLimit = 16 << 20

// drawingData remembers the data address of each drawing, by the markup
// of its SVG document. It weighs a drawing by its size, so what it holds
// is bounded in bytes.
var drawingData = boundedcache.New(drawingDataLimit, func(markup string, address string) int {
	return len(markup) + len(address)
})

// drawingDataOnce is the data address of the SVG document markup, minified
// and escaped once however many pages draw it: the frame of every page
// draws the same icons from its stylesheet, and minifying them again for
// each page took about seven percent of a static build of the docs.
func drawingDataOnce(markup string) string {
	if address, found := drawingData.Get(markup); found {
		return address
	}
	minified, err := assetMinifier.String(spriteAsset.mediaType, markup)
	if err != nil {
		minified = markup
	}
	address := drawingDataPrefix + escapeDrawingData(minified)
	drawingData.Put(markup, address)
	return address
}
