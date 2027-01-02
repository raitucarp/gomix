package element

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/value"
)

func TestSvgFromSizesADrawingMadeElsewhere(t *testing.T) {
	drawing, err := SvgString(`<svg viewBox="0 0 24 24"><path d="M1 1h2"></path></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	picture := drawing.Element()
	SvgFrom(picture).Size(value.Em(1))
	rendered := picture.Render()
	for _, want := range []string{`width="1em"`, `height="1em"`, `viewBox="0 0 24 24"`} {
		if !strings.Contains(rendered, want) {
			t.Errorf("%s missing in %s", want, rendered)
		}
	}
}

func TestStandaloneSvgNamesItsNamespace(t *testing.T) {
	rendered := Svg().Standalone().ShapeRenderingCrispEdges().Render()
	for _, want := range []string{`xmlns="http://www.w3.org/2000/svg"`, `shape-rendering="crispEdges"`} {
		if !strings.Contains(rendered, want) {
			t.Errorf("%s missing in %s", want, rendered)
		}
	}
}
