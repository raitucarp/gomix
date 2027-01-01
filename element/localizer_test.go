package element

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/i18n"
)

// greetingLocalizer writes a greeting for the language its element is
// rendered in, after the state's name.
const greetingLocalizer Localizer = "test-greeting"

func init() {
	RegisterLocalizer(greetingLocalizer, func(target *HtmlElement, language i18n.Language, state string) {
		greeting := map[i18n.Language]string{i18n.English: "Hello", i18n.Indonesian: "Halo", i18n.Japanese: "こんにちは"}[language]
		target.Children(Text(greeting+", "+state), Translation(shopCatalog.Phrase("Close")))
	})
}

// A localizer renders its element in the page's language, or in the
// language of the closest lang, before the phrases are said, and leaves
// no mark.
func TestLocalizerRendersInTheLanguageOfTheElement(t *testing.T) {
	first := Span().Element()
	greetingLocalizer.Attach(first, "Ana")
	second := Span().Element()
	greetingLocalizer.Attach(second, "Ken")
	page := Div(first, Div(second).Element().Lang("ja")).Element()
	rendered := page.RenderIn(i18n.Indonesian)
	for _, want := range []string{"<span>Halo, AnaTutup</span>", "<span>こんにちは, KenClose</span>"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("want %s in %s", want, rendered)
		}
	}
	if strings.Contains(rendered, localizerAttributePrefix) {
		t.Errorf("a localizer mark was left behind: %s", rendered)
	}
	if !strings.Contains(page.Render(), localizerAttributePrefix) {
		t.Error("RenderIn changed the element itself")
	}
}

// A mark for a localizer nobody registered is dropped.
func TestUnregisteredLocalizerIsDropped(t *testing.T) {
	target := Span(Text("kept")).Element()
	Localizer("test-unknown").Attach(target, "")
	if rendered := target.RenderIn(i18n.English); rendered != "<span>kept</span>" {
		t.Errorf("rendered %s", rendered)
	}
}
