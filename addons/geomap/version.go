package geomap

// Version is the MapLibre GL JS release the addon loads. It is pinned:
// the integrity hashes below belong to this release alone. Its 5.x line
// ships one script with its worker inside, so one hash covers it all.
const Version = "5.24.2"

// The addresses MapLibre is loaded from: its official CDN.
const (
	scriptAddress     = "https://unpkg.com/maplibre-gl@" + Version + "/dist/maplibre-gl.js"
	stylesheetAddress = "https://unpkg.com/maplibre-gl@" + Version + "/dist/maplibre-gl.css"
)

// The integrity hashes of the files at those addresses. The browser
// refuses a file whose content does not match.
const (
	scriptIntegrity     = "sha384-X6kbdejl82fAIaiA17OIV7LfhWyT6rQvwuUjE6h1+vcrMM+DMjVkzy6lgHDrNksF"
	stylesheetIntegrity = "sha384-uTttxo/aOKbdE5RlD/SPzSDoDmNvGlUYPjONi2MN/b7c9HPSvW07OIuyP7uL6jxK"
)
