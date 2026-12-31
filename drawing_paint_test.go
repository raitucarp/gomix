package gomix

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
)

// Drawings painted alike take one class, whose rule in the paint layer
// says how they are painted; a drawing's other attributes stay.
func TestDrawingsPaintedAlikeShareAClass(t *testing.T) {
	first, _ := element.SvgString(strings.Replace(drawn, "%s", "first", 1))
	second, _ := element.SvgString(strings.Replace(drawn, "%s", "second", 1))
	page := element.Div(first, second).Element()
	stylesheet := paintDrawings(page.GetNode())
	rendered := page.Render()

	if strings.Contains(rendered, "stroke=") || strings.Contains(rendered, "fill=") {
		t.Errorf("paint left on the drawings:\n%s", rendered)
	}
	if strings.Count(rendered, `class="`+paintClassPrefix) != 2 || !strings.Contains(rendered, `viewBox="0 0 24 24"`) {
		t.Errorf("the drawings lost their class or their own attributes:\n%s", rendered)
	}
	if strings.Count(stylesheet, ":where(") != 1 ||
		!strings.HasPrefix(stylesheet, "@layer gomix.paint{:where(."+paintClassPrefix) ||
		!strings.Contains(stylesheet, "{fill:none;stroke:currentColor}") {
		t.Errorf("wrong paint stylesheet: %s", stylesheet)
	}
}

// A size with no unit is in pixels, and a drawing with a single paint
// attribute keeps it.
func TestPaintSizesAndLoneAttributes(t *testing.T) {
	sized, _ := element.SvgString(`<svg width="24" height="1em" viewBox="0 0 24 24"><path d="M1 1h2"></path></svg>`)
	lone, _ := element.SvgString(`<svg fill="red" viewBox="0 0 24 24"><path d="M1 1h2"></path></svg>`)
	page := element.Div(sized, lone).Element()
	stylesheet := paintDrawings(page.GetNode())
	if !strings.Contains(stylesheet, "{width:24px;height:1em}") {
		t.Errorf("sizes not in CSS units: %s", stylesheet)
	}
	if !strings.Contains(page.Render(), `fill="red"`) {
		t.Errorf("a lone paint attribute moved:\n%s", page.Render())
	}
}
