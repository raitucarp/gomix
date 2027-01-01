package gomix

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

var titleMessages = i18n.MustLoad("gomix-page-title-test", fstest.MapFS{
	"messages/en.json": {Data: []byte(`{"Menu": "Our menu", "Bread": "Bread"}`)},
	"messages/id.json": {Data: []byte(`{"Menu": "Menu kami", "Bread": "Roti"}`)},
}, "messages", i18n.English)

// titledBakery names its pages with phrases, in English and Indonesian.
func titledBakery() *Application {
	content := PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("bread")) })
	return newApplication(Name("Bakery"), Web(
		SiteAddress("https://bakery.example"),
		SiteLanguages(i18n.English, i18n.Indonesian),
		TitleTemplate("{title} | Bakery"),
		PageCards(PageCardSettings{Folder: "/cards/", Width: 1200, Height: 630, Format: PicturePng, Draw: func(card PageCard) ([]byte, error) {
			return []byte("card of " + card.Title), nil
		}}),
		PageAt("/menu/", PageTitleTranslation(titleMessages.Phrase("Menu")), content),
		PageAt("/loaves/{name}", PageTitleTranslation(titleMessages.Phrase("Bread")), PageNoIndex(), content),
		PageAt("/about/", PageTitle("About us"), content),
	))
}

// A page named with a phrase is named in each language, in its tab and in
// its link preview, inside the title template.
func TestPageTitleIsSaidInThePageLanguage(t *testing.T) {
	router := titledBakery().handler()
	for _, test := range []struct {
		path  string
		wants []string
	}{
		{"/menu/", []string{
			"<title>Our menu | Bakery</title>",
			`<meta property="og:title" content="Our menu">`,
			`<meta property="og:image:alt" content="Our menu">`,
		}},
		{"/id/menu/", []string{
			"<title>Menu kami | Bakery</title>",
			`<meta property="og:title" content="Menu kami">`,
			`<meta property="og:image:alt" content="Menu kami">`,
		}},
		{"/id/loaves/rye", []string{"<title>Roti | Bakery</title>"}},
		{"/id/about/", []string{"<title>About us | Bakery</title>", `<meta property="og:title" content="About us">`}},
	} {
		page := get(t, router, test.path).Body.String()
		for _, want := range test.wants {
			if !strings.Contains(page, want) {
				t.Errorf("%s: want %s in:\n%.1500s", test.path, want, page)
			}
		}
	}
}

// A page's card is shared by every language, so it shows the title in the
// phrase's source language.
func TestPageCardShowsTheSourceLanguageTitle(t *testing.T) {
	router := titledBakery().handler()
	if body := get(t, router, "/cards/menu.png").Body.String(); body != "card of Our menu" {
		t.Errorf("the menu card is %q", body)
	}
}

// A child page that names itself neither way takes its parent's phrase,
// and a later plain title replaces an earlier phrase.
func TestPageTitlePhraseIsInherited(t *testing.T) {
	parent := newPage("/menu/")
	phrase := titleMessages.Phrase("Menu")
	parent.titlePhrase = &phrase
	parent.applyTitle("", nil, "{title} | Bakery")
	parent.children = []*Page{newPage("/menu/bread/")}
	child := parent.flattenPages()[0]
	if whole, plain := child.titlesIn(i18n.Indonesian); whole != "Menu kami | Bakery" || plain != "Menu kami" {
		t.Errorf("the child is titled %q, %q", whole, plain)
	}

	app := newApplication()
	page := newPage("/")
	for _, param := range []AppParam{PageTitleTranslation(phrase), PageTitle("Plain")} {
		if _, apply := param(app); apply != nil {
			apply(page)
		}
	}
	page.applyTitle("", nil, "")
	if whole, _ := page.titlesIn(i18n.Indonesian); whole != "Plain" {
		t.Errorf("the later plain title lost to the phrase: %q", whole)
	}
}
