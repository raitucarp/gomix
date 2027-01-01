package gomix

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

var bakeryMessages = i18n.MustLoad("gomix-site-languages-test", fstest.MapFS{
	"messages/en.json": {Data: []byte(`{"Welcome": "Fresh bread every morning", "Order": "Order {count:number} loaves", "Menu": "Menu"}`)},
	"messages/id.json": {Data: []byte(`{"Welcome": "Roti segar setiap pagi", "Order": "Pesan {count:number} roti", "Menu": "Menu"}`)},
	"messages/ar.json": {Data: []byte(`{"Welcome": "خبز طازج كل صباح"}`)},
}, "messages", i18n.English)

// multilingualBakery speaks English, Indonesian and Arabic.
func multilingualBakery() *Application {
	return newApplication(
		Name("Bakery"),
		Web(
			SiteAddress("https://bakery.example"),
			SiteLanguages(i18n.English, i18n.Indonesian, i18n.Arabic),
			Sitemap(),
			FragmentAt("/rye/reviews/", FragmentComponent(func(*Fragment) components.IsComponent {
				return element.P(element.Translation(bakeryMessages.Phrase("Welcome")))
			})),
			PageAt("/", PageTitle("Home"), PageComponent(func(page *Page) components.IsComponent {
				return element.Div(
					element.H1(element.Translation(bakeryMessages.Phrase("Welcome"))),
					element.Nav().Element().AriaTranslation("label", bakeryMessages.Phrase("Menu")),
					element.A(element.Translation(bakeryMessages.Phrase("Order", i18n.Number("count", 3)))).Href("/rye/"),
					element.A(element.Text("Feed")).Href("/feed.xml"),
					element.A(element.Text("Top")).Href("#top"),
					element.P(element.Text("language "+string(page.Language()))),
				)
			})),
			PageAt("/rye/", PageTitle("Rye"), PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("rye")) })),
		),
	)
}

// Each language's page says its phrases in that language, with lang and
// dir set, and points its links at pages in the same language.
func TestPagesAreSaidInTheLanguageOfTheirPath(t *testing.T) {
	router := multilingualBakery().getMuxRouter()
	english := get(t, router, "/").Body.String()
	indonesian := get(t, router, "/id/").Body.String()
	arabic := get(t, router, "/ar/").Body.String()
	for _, test := range []struct {
		name, page string
		wants      []string
	}{
		{"English", english, []string{`<html lang=en>`, "Fresh bread every morning", "Order 3 loaves", `href=/rye/`, "language en"}},
		{"Indonesian", indonesian, []string{`<html lang=id>`, "Roti segar setiap pagi", "Pesan 3 roti", `href=/id/rye/`, `href=/feed.xml`, `href=#top`, "language id"}},
		{"Arabic", arabic, []string{`<html lang=ar dir=rtl>`, "خبز طازج كل صباح", "Order 3 loaves", `href=/ar/rye/`}},
	} {
		for _, want := range test.wants {
			if !strings.Contains(test.page, want) {
				t.Errorf("%s: want %s in %s", test.name, want, test.page)
			}
		}
		if strings.Contains(test.page, "data-gomix-phrase") {
			t.Errorf("%s: a phrase was left unsaid", test.name)
		}
	}
	if !strings.Contains(english, `aria-label=Menu`) {
		t.Errorf("the attribute phrase is not said: %s", english)
	}
	if got := get(t, router, "/id/rye/"); got.Code != 200 {
		t.Errorf("/id/rye/ answered %d", got.Code)
	}
}

// A page tells search engines where it is in every language, and the
// sitemap lists each language with the others beside it.
func TestLanguagesAreToldToSearchEngines(t *testing.T) {
	app := multilingualBakery()
	rye := get(t, app.getMuxRouter(), "/id/rye/").Body.String()
	for _, want := range []string{
		`rel=canonical href=https://bakery.example/id/rye/`,
		`rel=alternate hreflang=en href=https://bakery.example/rye/`,
		`rel=alternate hreflang=id href=https://bakery.example/id/rye/`,
		`rel=alternate hreflang=ar href=https://bakery.example/ar/rye/`,
		`rel=alternate hreflang=x-default href=https://bakery.example/rye/`,
	} {
		if !strings.Contains(rye, want) {
			t.Errorf("want %s in %s", want, rye)
		}
	}
	sitemap, err := app.sitemap()
	if err != nil {
		t.Fatal(err)
	}
	written := string(sitemap)
	for _, want := range []string{
		`xmlns:xhtml="http://www.w3.org/1999/xhtml"`,
		`<loc>https://bakery.example/ar/rye/</loc>`,
		`<xhtml:link rel="alternate" hreflang="id" href="https://bakery.example/id/rye/"></xhtml:link>`,
	} {
		if !strings.Contains(written, want) {
			t.Errorf("want %s in %s", want, written)
		}
	}
	if got := strings.Count(written, "<loc>"); got != 6 {
		t.Errorf("the sitemap lists %d addresses, want 6", got)
	}
}

// Fragments are said in the language of their path too.
func TestFragmentsAreSaidInTheLanguageOfTheirPath(t *testing.T) {
	router := multilingualBakery().getMuxRouter()
	request := httptest.NewRequest("GET", "/id/rye/reviews/", nil)
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if body := response.Body.String(); !strings.Contains(body, "Roti segar setiap pagi") {
		t.Errorf("the fragment says %s", body)
	}
}

// Paths in the site point at the language; anything else stays.
func TestLocalAddress(t *testing.T) {
	languages := []i18n.Language{i18n.English, i18n.Indonesian}
	for address, want := range map[string]string{
		"/guides/":            "/id/guides/",
		"/":                   "/id/",
		"/guides/?page=2#x":   "/id/guides/?page=2#x",
		"/id/guides/":         "/id/guides/",
		"/feed.xml":           "/feed.xml",
		"/old.html":           "/id/old.html",
		"//cdn.example/x":     "//cdn.example/x",
		"https://example.com": "https://example.com",
		"#top":                "#top",
	} {
		if got := localAddress(address, i18n.Indonesian, languages, nil); got != want {
			t.Errorf("%s: got %s, want %s", address, got, want)
		}
	}
}
