package addon

import (
	"net/url"
	"testing"
)

// Each card's stylesheet loads only the letters of the sample word, so
// scrolling the catalogue downloads a few glyphs per family.
func TestCatalogueSamplesLoadTheirNameAlone(t *testing.T) {
	for _, font := range fontCatalogue {
		address, err := url.Parse(font.Sample.Link())
		if err != nil {
			t.Fatalf("%s: %v", font.Family, err)
		}
		query := address.Query()
		if query.Get("family") != font.Family || query.Get("text") != catalogueSampleText || query.Get("display") != "swap" {
			t.Errorf("%s loads %s", font.Family, address)
		}
	}
}
