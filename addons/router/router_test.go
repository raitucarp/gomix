package router_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/addons/router"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// generate builds a one-page static site with addons and returns its page.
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
	return string(page)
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

// An outlet carries its name and takes no box, so it leaves its children's
// layout alone.
func TestOutletIsNamedAndTakesNoBox(t *testing.T) {
	page := generate(t, func() components.IsComponent {
		return router.Outlet("page", element.Text("inside"))
	}, router.Addon())
	if !strings.Contains(page, "data-router-outlet=page") {
		t.Errorf("the outlet has no name:\n%s", page)
	}
	if !strings.Contains(page, "display:contents") {
		t.Errorf("the outlet takes a box of its own:\n%s", page)
	}
}

// Links that follow the page, and regions the router leaves alone, carry
// the attributes router.js reads.
func TestMarkersSetTheAttributesTheScriptReads(t *testing.T) {
	page := element.A(element.Text("Button")).Href("/components/button/").Element()
	router.CurrentPage(page)
	section := element.A(element.Text("Components")).Href("/components/").Element()
	router.CurrentSection(section)
	region := element.Div().Element()
	router.Off(region)
	for want, rendered := range map[string]string{
		`data-router-current="page"`:    page.Render(),
		`data-router-current="section"`: section.Render(),
		`data-router="off"`:             region.Render(),
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("want %s in %s", want, rendered)
		}
	}
}
