package selectbox

import (
	"net/url"
	"strings"
	"testing"
)

// The native picker draws the select's own check glyph, not the browser's
// text tick.
func TestCheckmarkDrawsTheCheckGlyph(t *testing.T) {
	all := strings.Join(recipe.CSS(ThemeDefault), "\n")
	start := strings.Index(all, "::checkmark{")
	if start < 0 {
		t.Fatalf("recipe CSS has no ::checkmark rule:\n%s", all)
	}
	rule := all[start : start+strings.Index(all[start:], "}")]
	for _, want := range []string{`content:""`, "mask-image:url(data:image/svg+xml,", "background-color:currentcolor"} {
		if !strings.Contains(strings.ToLower(rule), strings.ToLower(want)) {
			t.Errorf("::checkmark rule lacks %s: %s", want, rule)
		}
	}
}

func TestCheckGlyphImageIsAStandaloneSvg(t *testing.T) {
	address := checkGlyphImage()
	svg, err := url.QueryUnescape(strings.TrimPrefix(address, "data:image/svg+xml,"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, `xmlns="http://www.w3.org/2000/svg"`) {
		t.Errorf("check glyph image = %s, want an svg with its namespace", svg)
	}
	if strings.ContainsAny(strings.TrimPrefix(address, "data:"), ` "'()`) {
		t.Errorf("image address %s needs quotes in CSS", address)
	}
}
