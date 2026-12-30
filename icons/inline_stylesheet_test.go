package icons

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
)

// evaShaped is an icon written the way Eva Icons writes them.
const evaShaped = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><defs><style>.cls-1{fill:#fff;opacity:0;}.cls-2{fill:#231f20;}</style></defs><g><rect class="cls-1" width="24" height="24"/><path class="cls-2" style="stroke-width:2" d="M0 0h24"/></g></svg>`

func TestStylesheetMovesOntoItsShapes(t *testing.T) {
	svg, _ := element.SvgString(evaShaped)
	icon := svg.Element()
	inlineStylesheet(icon.GetNode())
	markup := icon.Render()
	for _, gone := range []string{"<style", "<defs", "class="} {
		if strings.Contains(markup, gone) {
			t.Errorf("icon = %s, still holds %s", markup, gone)
		}
	}
	for _, want := range []string{`style="fill:#fff;opacity:0;"`, `style="fill:#231f20;stroke-width:2"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("icon = %s, want %s", markup, want)
		}
	}
}

func TestInlinedInkTakesCurrentColor(t *testing.T) {
	svg, _ := element.SvgString(evaShaped)
	icon := svg.Element()
	inlineStylesheet(icon.GetNode())
	drawInCurrentColor(icon)
	if markup := icon.Render(); !strings.Contains(markup, "fill: currentColor") {
		t.Errorf("icon = %s, want its ink in currentColor", markup)
	}
}

func TestOtherClassesStay(t *testing.T) {
	svg, _ := element.SvgString(`<svg xmlns="http://www.w3.org/2000/svg"><style>.cls-1{fill:none}</style><path class="cls-1 accent" d="M0 0h1"/></svg>`)
	icon := svg.Element()
	inlineStylesheet(icon.GetNode())
	if markup := icon.Render(); !strings.Contains(markup, `class="accent"`) || !strings.Contains(markup, `style="fill:none;"`) {
		t.Errorf("icon = %s, want the accent class kept and fill:none inlined", markup)
	}
}

// A stylesheet with rules other than single classes is left alone, rather
// than half moved.
func TestComplexStylesheetStays(t *testing.T) {
	svg, _ := element.SvgString(`<svg xmlns="http://www.w3.org/2000/svg"><style>path:hover{fill:red}</style><path d="M0 0h1"/></svg>`)
	icon := svg.Element()
	inlineStylesheet(icon.GetNode())
	if markup := icon.Render(); !strings.Contains(markup, "path:hover{fill:red}") {
		t.Errorf("icon = %s, want its stylesheet kept", markup)
	}
}

func TestClassRules(t *testing.T) {
	rules, ok := classRules(" .st0{fill:#161616;}\n\t.st1 { stroke : #000 ; stroke-miterlimit:10 }\n")
	if !ok || rules["st0"] != "fill:#161616;" || rules["st1"] != "stroke : #000;stroke-miterlimit:10;" {
		t.Errorf("classRules = %v, %v", rules, ok)
	}
	if _, ok := classRules(".a .b{fill:none}"); ok {
		t.Error("a descendant selector was read as a class rule")
	}
}
