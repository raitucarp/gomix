package site

import (
	"encoding/json"
	"strings"
)

// illustrationTile is where one picture sits on its sprite sheet.
type illustrationTile struct {
	Sheet  string `json:"sheet"`
	Column int    `json:"column"`
	Row    int    `json:"row"`
}

// illustrationIndex is every picture of the site: the grid all sheets share,
// by page path the tile that illustrates the page, and the sheets that also
// come redrawn for dark mode.
type illustrationIndex struct {
	Columns int                         `json:"columns"`
	Rows    int                         `json:"rows"`
	Tiles   map[string]illustrationTile `json:"tiles"`
	// Dark lists the sheets redrawn for dark mode, each served under its
	// name and DarkSuffix with every picture in the same place.
	Dark       []string `json:"dark"`
	DarkSuffix string   `json:"darkSuffix"`
}

// illustrationsFolder is where the sheets and their index are served, and
// where they sit inside public.
const illustrationsFolder = "illustrations"

// illustrations is read once from public/illustrations/index.json.
var illustrations = readIllustrations()

func readIllustrations() illustrationIndex {
	var index illustrationIndex
	data, err := public.ReadFile("public/" + illustrationsFolder + "/index.json")
	if err != nil {
		return index
	}
	if err := json.Unmarshal(data, &index); err != nil {
		panic("public/illustrations/index.json: " + err.Error())
	}
	return index
}

// illustrationOf is the picture of the page at address. A page without one
// of its own borrows its nearest parent's: a package's reference page shows
// the reference picture, an icon set the icons picture.
func illustrationOf(address LocationPath) (illustrationTile, bool) {
	key := strings.Trim(string(address), "/")
	if key == "" {
		key = "home"
	}
	for {
		if tile, found := illustrations.Tiles[key]; found {
			return tile, true
		}
		parent := strings.LastIndex(key, "/")
		if parent < 0 {
			return illustrationTile{}, false
		}
		key = key[:parent]
	}
}
