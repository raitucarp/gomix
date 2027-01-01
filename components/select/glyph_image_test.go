package selectbox

import (
	"github.com/raitucarp/gomix/components/ui"
	"net/url"
	"strings"
	"testing"
)

func TestGlyphImageIsAStandaloneSvg(t *testing.T) {
	address := glyphImage(ui.GlyphCheck)
	svg, err := url.QueryUnescape(strings.TrimPrefix(address, "data:image/svg+xml,"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, `xmlns="http://www.w3.org/2000/svg"`) {
		t.Errorf("glyph image = %s, want an svg with its namespace", svg)
	}
	if strings.ContainsAny(strings.TrimPrefix(address, "data:"), ` "'()`) {
		t.Errorf("image address %s needs quotes in CSS", address)
	}
}
