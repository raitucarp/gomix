package geomap

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

func render(t *testing.T, node *html.Node) string {
	t.Helper()
	var markup strings.Builder
	if err := html.Render(&markup, node); err != nil {
		t.Fatal(err)
	}
	return markup.String()
}

func assertHas(t *testing.T, markup string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(markup, want) {
			t.Errorf("lacks %s", want)
		}
	}
}

func jakarta() *ViewComponent {
	return View(At(-6.1754, 106.8272), ZoomCity,
		Marker(At(-6.1754, 106.8272), "National Monument").Popup(element.Text("Open daily from 08:00")),
		Marker(At(-6.1702, 106.8310), "Istiqlal Mosque"),
	)
}

func TestTheDescriptionPutsLongitudeFirst(t *testing.T) {
	markup := render(t, jakarta().Element().GetNode())
	marker := `data-map-description="">`
	start := strings.Index(markup, marker) + len(marker)
	end := strings.Index(markup[start:], "</script>")
	var read struct {
		Style   string
		Center  [2]float64
		Zoom    float64
		Markers []struct {
			Position [2]float64
			Label    string
			Popup    bool
		}
	}
	if err := json.Unmarshal([]byte(markup[start:start+end]), &read); err != nil {
		t.Fatalf("description is not JSON: %v", err)
	}
	if read.Center != [2]float64{106.8272, -6.1754} || read.Zoom != float64(ZoomCity) || read.Style != DefaultStyle {
		t.Errorf("centre %v, zoom %v, style %q", read.Center, read.Zoom, read.Style)
	}
	if len(read.Markers) != 2 || !read.Markers[0].Popup || read.Markers[1].Popup || read.Markers[1].Label != "Istiqlal Mosque" {
		t.Errorf("markers %+v", read.Markers)
	}
}

func TestTheMapIsANamedRegionWithAListOfPlaces(t *testing.T) {
	markup := render(t, jakarta().Height(420).Element().GetNode())
	assertHas(t, markup,
		`data-map=""`, `role="region"`, `--gomix-map-height:420px`, `data-map-canvas=""`,
		`data-map-places=""`, `data-map-place="0"`, "<strong>National Monument</strong>",
		`data-map-popup=""`, "Open daily from 08:00", `data-map-place="1"`,
	)
	labelled := render(t, jakarta().Label("Central Jakarta").Element().GetNode())
	assertHas(t, labelled, `aria-label="Central Jakarta"`)
}

func TestTheDefaultNameIsSaidInThePagesLanguage(t *testing.T) {
	markup := jakarta().Element().RenderIn(i18n.Language("de"))
	assertHas(t, markup, `aria-label="Karte"`)
}

func TestAMapWithoutMarkersHasNoList(t *testing.T) {
	markup := render(t, View(At(0, 0), ZoomWorld).Element().GetNode())
	if strings.Contains(markup, placesAttribute) {
		t.Error("an empty list of places was rendered")
	}
}

func TestOnlyPagesWithAMapLoadMapLibreWithItsIntegrity(t *testing.T) {
	page := func(content *element.HtmlElement) *html.Node {
		document, err := html.Parse(strings.NewReader("<html><head></head><body>" + content.Render() + "</body></html>"))
		if err != nil {
			t.Fatal(err)
		}
		return document
	}
	if css := mapPage(theme.Default, page(element.P(element.Text("no map")).Element())); css != "" {
		t.Error("a page without a map got the stylesheet")
	}
	document := page(jakarta().Element())
	css := mapPage(theme.Default, document)
	markup := render(t, document)
	assertHas(t, css, "[data-map]", "--gomix-map-height")
	assertHas(t, markup,
		`src="`+scriptAddress+`"`, `integrity="`+scriptIntegrity+`"`,
		`href="`+stylesheetAddress+`"`, `integrity="`+stylesheetIntegrity+`"`, `crossorigin="anonymous"`,
		"maplibregl.Marker",
	)
	if !strings.Contains(scriptAddress, "@"+Version+"/") || !strings.HasPrefix(scriptIntegrity, "sha384-") {
		t.Error("the script is not pinned to Version with a hash")
	}
}

func TestStylesGivenThroughComponentStay(t *testing.T) {
	view := jakarta()
	view.Component().El.AddAttribute("data-styled", "")
	if !strings.Contains(render(t, view.Element().GetNode()), `data-styled=""`) {
		t.Error("the map was built again and lost its styles")
	}
	if strings.Contains(render(t, view.Height(200).Element().GetNode()), `data-styled=""`) || !strings.Contains(render(t, view.Element().GetNode()), "200px") {
		t.Error("a builder method did not build the map again")
	}
}
