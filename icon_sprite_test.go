package gomix

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
)

// drawn is an icon's markup, large enough to share.
const drawn = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" data-place="%s"><path d="M5 12h14"></path><path d="m12 5 7 7-7 7"></path><circle cx="12" cy="12" r="10"></circle></svg>`

// An icon shown twice is drawn once in the sprite, and each place keeps
// its own attributes and refers to it; an icon shown once stays as it is.
func TestRepeatedIconsAreDrawnOnce(t *testing.T) {
	once, err := element.SvgString(`<svg viewBox="0 0 24 24"><path d="M1 1h22v22H1z"></path><path d="M4 4h16v16H4z"></path><path d="M8 8h8v8H8z"></path></svg>`)
	if err != nil {
		t.Fatal(err)
	}
	first, _ := element.SvgString(strings.Replace(drawn, "%s", "first", 1))
	second, _ := element.SvgString(strings.Replace(drawn, "%s", "second", 1))
	page := element.Div(first, second, once).Element()
	shareRepeatedIcons(page.GetNode())
	rendered := page.Render()

	if got := strings.Count(rendered, `<path d="M5 12h14">`); got != 1 {
		t.Errorf("the repeated icon is drawn %d times:\n%s", got, rendered)
	}
	if got := strings.Count(rendered, `<use href="#gomix-icon-`); got != 2 {
		t.Errorf("%d places refer to the icon:\n%s", got, rendered)
	}
	if !strings.Contains(rendered, `<svg id="gomix-icons" hidden="" aria-hidden="true"><defs><g id="gomix-icon-`) {
		t.Errorf("no hidden sprite:\n%s", rendered)
	}
	if !strings.Contains(rendered, `data-place="first"`) || !strings.Contains(rendered, `data-place="second"`) {
		t.Errorf("a place lost its own attributes:\n%s", rendered)
	}
	if !strings.Contains(rendered, `<path d="M1 1h22v22H1z">`) || strings.Count(rendered, "<use") != 2 {
		t.Errorf("the icon shown once changed:\n%s", rendered)
	}
}

// A drawing with a title keeps it where it is, naming only that drawing.
func TestTitledDrawingsStay(t *testing.T) {
	titled := strings.Replace(drawn, "<path", "<title>Next</title><path", 1)
	first, _ := element.SvgString(strings.Replace(titled, "%s", "a", 1))
	second, _ := element.SvgString(strings.Replace(titled, "%s", "b", 1))
	page := element.Div(first, second).Element()
	shareRepeatedIcons(page.GetNode())
	if strings.Contains(page.Render(), "<use") {
		t.Errorf("a titled drawing was shared:\n%s", page.Render())
	}
}
