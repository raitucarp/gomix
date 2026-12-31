package element

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/raitucarp/gomix/i18n"
)

var shopCatalog = i18n.MustLoad("element-test", fstest.MapFS{
	"messages/en.json": {Data: []byte(`{"Close": "Close", "Basket": {"one": "{count:number} loaf", "other": "{count:number} loaves"}}`)},
	"messages/id.json": {Data: []byte(`{"Close": "Tutup", "Basket": {"other": "{count:number} roti"}}`)},
}, "messages", i18n.English)

// Before a page says it, a translation reads in its source language, so a
// tree rendered on its own still makes sense.
func TestTranslationReadsInItsSourceLanguageUntilTranslated(t *testing.T) {
	button := Button(Translation(shopCatalog.Phrase("Close"))).Element()
	button.AriaTranslation("label", shopCatalog.Phrase("Basket", i18n.Number("count", 2)))
	rendered := button.Render()
	if !strings.Contains(rendered, ">Close</span>") || !strings.Contains(rendered, `aria-label="2 loaves"`) {
		t.Errorf("untranslated: %s", rendered)
	}
}

// TranslateNode says every phrase in the page's language and leaves no mark.
func TestTranslateSaysEveryPhraseInTheLanguage(t *testing.T) {
	button := Button(Text("× "), Translation(shopCatalog.Phrase("Close"))).Element()
	button.AriaTranslation("label", shopCatalog.Phrase("Basket", i18n.Number("count", 2)))
	button.TitleTranslation(shopCatalog.Phrase("Close"))
	TranslateNode(button.GetNode(), i18n.Indonesian)
	rendered := button.Render()
	for _, want := range []string{"<button", "× Tutup</button>", `aria-label="2 roti"`, `title="Tutup"`} {
		if !strings.Contains(rendered, want) {
			t.Errorf("want %s in %s", want, rendered)
		}
	}
	if strings.Contains(rendered, "data-gomix-phrase") || strings.Contains(rendered, "<span") {
		t.Errorf("a mark was left behind: %s", rendered)
	}
}

// A translation that is the whole tree keeps its element and takes the
// words.
func TestTranslateAtTheRoot(t *testing.T) {
	alone := Translation(shopCatalog.Phrase("Close"))
	TranslateNode(alone.GetNode(), i18n.Indonesian)
	if rendered := alone.Render(); rendered != "<span>Tutup</span>" {
		t.Errorf("got %s", rendered)
	}
}

// A template attribute holds the template in the page's language, with its
// placeholders left in for a script, and leaves no mark.
func TestTranslateWritesTemplatesInTheLanguage(t *testing.T) {
	region := Div().Element().TemplateTranslation("data-message-basket", shopCatalog.Template("Basket"))
	if rendered := region.Render(); !strings.Contains(rendered, `{count} loaves`) {
		t.Errorf("untranslated: %s", rendered)
	}
	TranslateNode(region.GetNode(), i18n.Indonesian)
	rendered := region.Render()
	if want := `data-message-basket="{&#34;selector&#34;:&#34;count&#34;,&#34;forms&#34;:{&#34;other&#34;:&#34;{count} roti&#34;}}"`; !strings.Contains(rendered, want) {
		t.Errorf("want %s in %s", want, rendered)
	}
	if strings.Contains(rendered, "data-gomix-template") {
		t.Errorf("a mark was left behind: %s", rendered)
	}
}

// A value set on an attribute later replaces the phrase it was given, so
// a component's own label wins over its default.
func TestALaterValueReplacesAPhrase(t *testing.T) {
	button := Button().Element().AriaTranslation("label", shopCatalog.Phrase("Close"))
	button.Aria("label", "Dismiss the offer")
	TranslateNode(button.GetNode(), i18n.Indonesian)
	if rendered := button.Render(); !strings.Contains(rendered, `aria-label="Dismiss the offer"`) || strings.Contains(rendered, "Tutup") {
		t.Errorf("the default came back: %s", rendered)
	}
}

// RenderIn says the phrases of a copy, leaving the element as it was.
func TestRenderInSaysACopy(t *testing.T) {
	button := Button(Translation(shopCatalog.Phrase("Close"))).Element()
	if got, want := button.RenderIn(i18n.Indonesian), "<button>Tutup</button>"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if !strings.Contains(button.Render(), "data-gomix-phrase") {
		t.Errorf("the element itself was translated: %s", button.Render())
	}
}

// A part of a page marked with another lang says its phrases in that
// language.
func TestAPartWithItsOwnLanguage(t *testing.T) {
	part := Div(
		Button(Translation(shopCatalog.Phrase("Close"))),
		Section(Button(Translation(shopCatalog.Phrase("Close")))).Element().InLanguage(i18n.Indonesian),
	).Element()
	want := "<div><button>Close</button><section lang=\"id\" dir=\"ltr\"><button>Tutup</button></section></div>"
	if got := part.RenderIn(i18n.English); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
