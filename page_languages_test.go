package gomix

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// iconShop speaks English, Indonesian and Japanese, but its icon list only
// English, and its menu Japanese too.
func iconShop() *Application {
	return newApplication(
		Name("Icons"),
		Web(
			SiteAddress("https://icons.example"),
			SiteLanguages(i18n.English, i18n.Indonesian, i18n.Japanese),
			Sitemap(),
			PageAt("/", PageTitle("Home"), PageComponent(func(page *Page) components.IsComponent {
				links := []element.IsElement{
					element.A(element.Text("Icons")).Href("/icons/"),
					element.A(element.Text("Menu")).Href("/menu/"),
					element.A(element.Text("Guides")).Href("/guides/"),
				}
				for _, language := range page.SpokenLanguages() {
					links = append(links, element.A(element.Text(string(language))).Href(page.AddressIn(language)).HrefLang(element.LanguageCode(language)))
				}
				links = append(links, element.A(element.Text("Code")).Href("/code/menu/"))
				return element.Nav(links...)
			})),
			PageAt("/icons/", PageTitle("Icons"), PageLanguages(i18n.English), PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("icons")) })),
			PageAt("/menu/", PageTitle("Menu"), PageLanguages(i18n.Japanese), PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("menu")) })),
			FragmentAt("/code/menu/", FragmentLanguages(i18n.English), FragmentComponent(func(*Fragment) components.IsComponent { return element.Pre(element.Text("menu.go")) })),
			PageAt("/guides/", PageTitle("Guides"), PageComponent(func(*Page) components.IsComponent { return element.P(element.Text("guides")) })),
		),
	)
}

// A page is served only in the languages it names and the site's default.
func TestPageIsServedOnlyInItsLanguages(t *testing.T) {
	router := iconShop().getMuxRouter()
	for path, want := range map[string]int{
		"/icons/": 200, "/id/icons/": 404, "/ja/icons/": 404,
		"/menu/": 200, "/ja/menu/": 200, "/id/menu/": 404,
		"/id/guides/": 200, "/ja/guides/": 200,
	} {
		if got := get(t, router, path).Code; got != want {
			t.Errorf("%s answered %d, want %d", path, got, want)
		}
	}
}

// A fragment is served only in the languages it names and the default.
func TestFragmentIsServedOnlyInItsLanguages(t *testing.T) {
	router := iconShop().getMuxRouter()
	for path, want := range map[string]int{"/code/menu/": 200, "/id/code/menu/": 404, "/ja/code/menu/": 404} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("HX-Request", "true")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != want {
			t.Errorf("%s answered %d, want %d", path, response.Code, want)
		}
	}
}

// A page in another language links to a page it lacks at its default
// address, and leaves a link that names its language as it is.
func TestLinksPointAtLanguagesThePageHas(t *testing.T) {
	router := iconShop().getMuxRouter()
	indonesian := get(t, router, "/id/").Body.String()
	for _, want := range []string{`href=/icons/>`, `href=/menu/>`, `href=/id/guides/>`, `href=/code/menu/>`, `href=/ hreflang=en`, `href=/id/ hreflang=id`, `href=/ja/ hreflang=ja`} {
		if !strings.Contains(indonesian, want) {
			t.Errorf("want %s in %s", want, indonesian)
		}
	}
	if japanese := get(t, router, "/ja/").Body.String(); !strings.Contains(japanese, `href=/ja/menu/>`) {
		t.Errorf("the Japanese page does not link to the Japanese menu: %s", japanese)
	}
}

// Search engines and the sitemap hear only of the languages a page has.
func TestSearchEnginesHearOfThePagesLanguages(t *testing.T) {
	app := iconShop()
	router := app.getMuxRouter()
	if icons := get(t, router, "/icons/").Body.String(); strings.Contains(icons, "hreflang") {
		t.Errorf("a page in one language lists alternates: %s", icons)
	}
	menu := get(t, router, "/menu/").Body.String()
	if !strings.Contains(menu, `hreflang=ja`) || strings.Contains(menu, `hreflang=id`) {
		t.Errorf("the menu's alternates are wrong: %s", menu)
	}
	sitemap, err := app.sitemap()
	if err != nil {
		t.Fatal(err)
	}
	for _, unwanted := range []string{"icons.example/id/icons/", "icons.example/ja/icons/", "icons.example/id/menu/"} {
		if strings.Contains(string(sitemap), unwanted) {
			t.Errorf("the sitemap lists %s", unwanted)
		}
	}
	if !strings.Contains(string(sitemap), "icons.example/ja/menu/") {
		t.Errorf("the sitemap leaves out the Japanese menu:\n%s", sitemap)
	}
}

// A static build writes a page only in its languages.
func TestStaticBuildWritesThePagesLanguages(t *testing.T) {
	app := iconShop()
	var icons *Page
	for _, page := range app.flattenPages() {
		if page.path == "/icons/" {
			icons = page
		}
	}
	if got := strings.Join(app.pageAddresses(icons, []string{"/icons/"}), " "); got != "/icons/" {
		t.Errorf("addresses = %s", got)
	}
}
