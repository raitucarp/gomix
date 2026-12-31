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
