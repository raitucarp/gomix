package command

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

var searchMessages = i18n.MustLoad("gomix-command-translation-test", fstest.MapFS{
	"messages/en.json": {Data: []byte(`{"Search": "Search the site", "Find": "Find a page", "Nothing": "Nothing matches."}`)},
	"messages/id.json": {Data: []byte(`{"Search": "Cari di situs", "Find": "Cari halaman", "Nothing": "Tidak ada yang cocok."}`)},
}, "messages", i18n.English)

// The label, placeholder and empty message can be phrases, said in the
// page's language.
func TestPaletteTakesPhrases(t *testing.T) {
	palette := actions().
		LabelTranslation(searchMessages.Phrase("Search")).
		PlaceholderTranslation(searchMessages.Phrase("Find")).
		EmptyTranslation(searchMessages.Phrase("Nothing"))
	node := palette.Element().GetNode()
	element.TranslateNode(node, i18n.Indonesian)
	html := palette.Element().Render()
	for _, want := range []string{`aria-label="Cari di situs"`, `placeholder="Cari halaman"`, "Tidak ada yang cocok."} {
		if !strings.Contains(html, want) {
			t.Errorf("want %s in %s", want, html)
		}
	}
}
