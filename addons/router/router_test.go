package router_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/addons/router"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// sharedFile is the address of a shared file a page links.
var sharedFile = regexp.MustCompile(`(?:src|href)="?(/public/(?:css|js)/[^"> ]+)`)

// generate builds a one-page static site with addons and returns its page,
// followed by the shared scripts and stylesheets it links, as it runs.
func generate(t *testing.T, body func() components.IsComponent, addons ...gomix.AppParam) string {
	t.Helper()
	directory := t.TempDir()
	gomix.App(
		gomix.Static(directory),
		gomix.Web(
			gomix.WebAddons(addons...),
			gomix.PageAt("/", gomix.PageComponent(func(*gomix.Page) components.IsComponent { return body() })),
		),
	)
	page, err := os.ReadFile(filepath.Join(directory, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	runs := string(page)
	for _, match := range sharedFile.FindAllStringSubmatch(string(page), -1) {
		file, err := os.ReadFile(filepath.Join(directory, filepath.FromSlash(match[1])))
		if err != nil {
			t.Fatal(err)
		}
		runs += "\n" + string(file)
	}
	return runs
}

// The router comes with htmx, once, even when htmx is added as well.
func TestAddonLoadsTheRouterAndHtmxOnce(t *testing.T) {
	text := func() components.IsComponent { return element.Text("hello") }
	for name, addons := range map[string][]gomix.AppParam{
		"router alone":     {router.Addon()},
		"htmx then router": {htmx.Addon(), router.Addon()},
		"router twice":     {router.Addon(), router.Addon()},
	} {
		page := generate(t, text, addons...)
		if count := strings.Count(page, "htmx.org@"); count != 1 {
			t.Errorf("%s: the page loads htmx %d times", name, count)
		}
		if count := strings.Count(page, "gomixRouter"); count == 0 || count != strings.Count(generate(t, text, router.Addon()), "gomixRouter") {
			t.Errorf("%s: the page does not hold the router script once", name)
		}
	}
}

// Each mark writes the attribute router.js reads, on the component's own
// element, and the shortcuts write what their option does.
func TestMarksSetTheAttributesTheScriptReads(t *testing.T) {
	link := func() *element.HtmlElement {
		return element.A(element.Text("Button")).Href("/components/button/").Element()
	}
	for want, navigation := range map[string]*router.Navigation{
		`data-router-outlet="page"`:                   router.Router(element.Div()).Outlet("page"),
		`data-router-current="page"`:                  router.Router(link()).CurrentPage(),
		`data-router-current="section"`:               router.Router(link()).Current(router.CurrentSection),
		`data-router-addresses="/elements/ /styles/"`: router.Router(element.Button()).CurrentUnder("/elements/", "/styles/"),
		`data-router-preload="sight"`:                 router.Router(link()).PreloadOnSight(),
		`data-router-preload="never"`:                 router.Router(element.Nav()).Preload(router.PreloadNever),
		`data-router="off"`:                           router.Router(element.Div()).NoRouting(),
		`data-router-transition="mascot"`:             router.Router(element.Img()).TransitionName("mascot"),
	} {
		if rendered := navigation.Render(); !strings.Contains(rendered, want) {
			t.Errorf("want %s in %s", want, rendered)
		}
	}
}

// The addon writes its settings as meta tags for router.js: when links
// preload, and whether swaps animate.
func TestAddonWritesItsSettings(t *testing.T) {
	text := func() components.IsComponent { return element.Text("hello") }
	plain := generate(t, text, router.Addon())
	if !strings.Contains(plain, `<meta name=gomix-router-preload content="intent">`) || strings.Contains(plain, "gomix-router-transitions") {
		t.Errorf("default settings: got %s", plain)
	}
	chosen := generate(t, text, router.Addon(router.DefaultPreload(router.PreloadNever), router.ViewTransitions()))
	for _, want := range []string{`<meta name=gomix-router-preload content="never">`, `<meta name=gomix-router-transitions content="on">`} {
		if !strings.Contains(chosen, want) {
			t.Errorf("want %s in %s", want, chosen)
		}
	}
}

// The router merges the next page's icon sprite under the id pages give
// it, so the icons a swapped page shows keep their drawings.
func TestRouterKnowsTheIconSprite(t *testing.T) {
	icon := func() components.IsComponent {
		drawing := `<svg viewBox="0 0 24 24"><path d="M5 12h14"></path><path d="m12 5 7 7-7 7"></path><circle cx="12" cy="12" r="10"></circle></svg>`
		first, _ := element.SvgString(drawing)
		second, _ := element.SvgString(drawing)
		return element.Div(first, second)
	}
	page := generate(t, icon, router.Addon())
	sprite := regexp.MustCompile(`<svg id="?([a-z-]+)"? hidden`).FindStringSubmatch(page)
	if sprite == nil {
		t.Fatalf("the page has no icon sprite:\n%s", page)
	}
	script := page[strings.Index(page, "gomixRouter"):]
	if !strings.Contains(script, `"`+sprite[1]+`"`) {
		t.Errorf("the router does not look for the sprite %q", sprite[1])
	}
}
