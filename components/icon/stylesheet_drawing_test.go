package icon

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
)

func TestFromStylesheetMarksTheIconToBeDrawnInPlace(t *testing.T) {
	html := Glyph(glyph.Check).SizeSm().FromStylesheet().Element().Render()
	for _, want := range []string{components.StylesheetDrawingAttribute + `="` + string(components.StylesheetDrawingInPlace) + `"`, `aria-hidden="true"`, `data-size="sm"`} {
		if !strings.Contains(html, want) {
			t.Errorf("icon lacks %s:\n%s", want, html)
		}
	}
}

func TestBeforeParentMarksTheIconToBeDrawnBeforeItsParent(t *testing.T) {
	html := Glyph(glyph.Check).BeforeParent().Element().Render()
	if !strings.Contains(html, components.StylesheetDrawingAttribute+`="`+string(components.StylesheetDrawingBeforeParent)+`"`) {
		t.Errorf("icon not marked to be drawn before its parent:\n%s", html)
	}
}

func TestALabelledIconKeepsItsSvg(t *testing.T) {
	for _, html := range []string{
		Glyph(glyph.Check).FromStylesheet().Label("Done").Element().Render(),
		Glyph(glyph.Check).BeforeParent().Label("Done").Element().Render(),
	} {
		if strings.Contains(html, components.StylesheetDrawingAttribute) {
			t.Errorf("a labelled icon is still marked to leave the markup:\n%s", html)
		}
	}
}
