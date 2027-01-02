package element

import (
	"testing"

	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/internal/generatedname"
)

// RenderIn numbers the names in the markup in the order they come, so it
// reads the same however many names the program declared before.
func TestRenderInNumbersItsNames(t *testing.T) {
	marked := func() *HtmlElement {
		target := generatedname.New("Element")
		button := Button().Element()
		button.AddAttribute("_", "on click toggle @hidden on #"+target)
		return Div(button, Div().Element().Id(ElementIdentifier(target))).Element()
	}
	first := marked().RenderIn(i18n.English)
	generatedname.New("Element")
	second := marked().RenderIn(i18n.English)
	want := `<div><button _="on click toggle @hidden on #gomixElement1"></button><div id="gomixElement1"></div></div>`
	if first != want || second != want {
		t.Errorf("got\n%s\n%s\nwant\n%s", first, second, want)
	}
}
