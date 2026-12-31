package icons

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
)

func TestIconWithoutFillTakesCurrentColor(t *testing.T) {
	svg, _ := element.SvgString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M0 0h24v24H0z"/></svg>`)
	icon := svg.Element()
	drawInCurrentColor(icon)
	if markup := icon.Render(); !strings.Contains(markup, `fill="currentColor"`) {
		t.Errorf("icon = %s, want fill=\"currentColor\"", markup)
	}
}

func TestIconKeepsItsOwnFill(t *testing.T) {
	svg, _ := element.SvgString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor"><path d="M0 0h24"/></svg>`)
	icon := svg.Element()
	drawInCurrentColor(icon)
	if markup := icon.Render(); strings.Count(markup, "fill=") != 1 || !strings.Contains(markup, `fill="none"`) {
		t.Errorf("icon = %s, want its fill left alone", markup)
	}
}

func TestBlackShapesTakeCurrentColor(t *testing.T) {
	svg, _ := element.SvgString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M0 0h1"/><path stroke="black" d="M0 0h2"/><path style="fill: #1e1e23" d="M0 0h3"/><path fill="#2F88FF" d="M0 0h4"/></svg>`)
	icon := svg.Element()
	drawInCurrentColor(icon)
	markup := icon.Render()
	for _, want := range []string{`fill="currentColor" d="M0 0h1"`, `stroke="currentColor"`, `style="fill: currentColor"`, `fill="#2F88FF"`} {
		if !strings.Contains(markup, want) {
			t.Errorf("icon = %s, want %s", markup, want)
		}
	}
}

func TestNearlyBlack(t *testing.T) {
	for colour, want := range map[string]bool{
		"#000": true, "#000000": true, "black": true, "#1e1e23": true, " #111111ff": true,
		"#37474f": false, "#fff": false, "none": false, "currentColor": false, "url(#a)": false,
	} {
		if got := isNearlyBlack(colour); got != want {
			t.Errorf("isNearlyBlack(%q) = %v, want %v", colour, got, want)
		}
	}
}

func TestStylesheetFillsTakeCurrentColor(t *testing.T) {
	got := recolourStylesheet(".cls-1{fill:#fff;opacity:0;}.cls-2{fill:#231f20;}")
	if want := ".cls-1{fill:#fff;opacity:0;}.cls-2{fill:currentColor;}"; got != want {
		t.Errorf("stylesheet = %q, want %q", got, want)
	}
}
