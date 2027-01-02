package gomix

import (
	"strings"
	"testing"
)

// A drawing's data address is the same whether it is made afresh or kept.
func TestDrawingDataOnceIsTheDrawingsDataAddress(t *testing.T) {
	markup := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M 4 12 L 20 12" stroke="currentColor"></path></svg>`
	first, again := drawingDataOnce(markup), drawingDataOnce(markup)
	minified, err := assetMinifier.String(spriteAsset.mediaType, markup)
	if err != nil {
		t.Fatal(err)
	}
	want := drawingDataPrefix + escapeDrawingData(minified)
	if first != want || again != want {
		t.Errorf("data addresses %q and %q, want %q", first, again, want)
	}
	if !strings.HasPrefix(first, drawingDataPrefix) || strings.Contains(first, "<") {
		t.Errorf("the data address is not escaped: %s", first)
	}
}
