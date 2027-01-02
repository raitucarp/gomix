package gomix

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// marked is drawn marked to be drawn from the stylesheet at place.
func marked(t *testing.T, markup string, place components.StylesheetDrawingPlace) *element.HtmlElement {
	t.Helper()
	icon := drawing(t, markup, "")
	icon.AddAttribute(components.StylesheetDrawingAttribute, string(place))
	return icon
}

// A drawing drawn in place becomes an empty span with a class, keeping its
// data attributes, and the stylesheet draws it once as a mask in the colour
// of the text.
func TestADrawingInPlaceIsDrawnByTheStylesheet(t *testing.T) {
	first := marked(t, drawn, components.StylesheetDrawingInPlace)
	first.AddAttribute("class", "gomix-icon")
	first.AddAttribute("data-size", "sm")
	page := element.Div(first, marked(t, drawn, components.StylesheetDrawingInPlace)).Element()
	stylesheet := drawFromStylesheet(page.GetNode())
	rendered := page.Render()

	if strings.Contains(rendered, "<svg") || strings.Contains(rendered, "<path") || strings.Contains(rendered, components.StylesheetDrawingAttribute) {
		t.Errorf("the drawing is still in the page:\n%s", rendered)
	}
	if !strings.Contains(rendered, `class="gomix-icon `+drawingClassPrefix) || !strings.Contains(rendered, `data-size="sm"`) {
		t.Errorf("the span lost the drawing's class or data attributes:\n%s", rendered)
	}
	for _, dropped := range []string{"aria-hidden", "viewBox", "stroke"} {
		if strings.Contains(rendered, dropped) {
			t.Errorf("the span keeps %s:\n%s", dropped, rendered)
		}
	}
	if strings.Count(stylesheet, "--gomix-drawing:") != 1 {
		t.Errorf("the drawing is not drawn once:\n%s", stylesheet)
	}
	for _, want := range []string{
		"@layer " + components.LayerPaint + " {",
		"background-color: currentColor;",
		"mask: var(--gomix-drawing) center / contain no-repeat;",
		`url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg'`,
		"stroke='currentColor'",
	} {
		if !strings.Contains(stylesheet, want) {
			t.Errorf("stylesheet lacks %q:\n%s", want, stylesheet)
		}
	}
	if strings.Contains(stylesheet, "::before") {
		t.Errorf("a drawing in place is drawn before something:\n%s", stylesheet)
	}
}

// A drawing before its parent leaves no element: the parent takes the class
// and the stylesheet draws the drawing as its ::before.
func TestADrawingBeforeItsParentIsItsParentsBefore(t *testing.T) {
	link := element.A(marked(t, drawn, components.StylesheetDrawingBeforeParent), element.Text("Box")).Href("/box").Element()
	page := element.Div(link).Element()
	stylesheet := drawFromStylesheet(page.GetNode())
	rendered := page.Render()

	if !strings.Contains(rendered, `<a href="/box" class="`+drawingBeforeClassPrefix) || !strings.Contains(rendered, `">Box</a>`) {
		t.Errorf("the link does not carry the drawing alone:\n%s", rendered)
	}
	if strings.Contains(rendered, "<span") || strings.Contains(rendered, "<svg") {
		t.Errorf("the drawing left an element:\n%s", rendered)
	}
	for _, want := range []string{"::before {", `content: "";`, "." + drawingBeforeClassPrefix} {
		if !strings.Contains(stylesheet, want) {
			t.Errorf("stylesheet lacks %q:\n%s", want, stylesheet)
		}
	}
}

// A drawing asked to go before its parent but not first in it is drawn in
// place.
func TestADrawingAfterTextIsDrawnInPlace(t *testing.T) {
	link := element.A(element.Text("Next"), marked(t, drawn, components.StylesheetDrawingBeforeParent)).Element()
	page := element.Div(link).Element()
	drawFromStylesheet(page.GetNode())
	rendered := page.Render()
	if !strings.Contains(rendered, `Next<span `) || !strings.Contains(rendered, `class="`+drawingClassPrefix) {
		t.Errorf("the drawing is not drawn in place:\n%s", rendered)
	}
}

// In forced colours mode the drawings take a system colour, since the
// colour of the text no longer reaches a background: that of links inside
// a link and of text elsewhere.
func TestDrawingsStayVisibleInForcedColours(t *testing.T) {
	page := element.Div(
		element.A(marked(t, drawn, components.StylesheetDrawingBeforeParent), element.Text("Box")),
		marked(t, drawn, components.StylesheetDrawingInPlace),
	).Element()
	stylesheet := drawFromStylesheet(page.GetNode())
	forced, found := strings.CutPrefix(stylesheet[strings.Index(stylesheet, "@media (forced-colors: active)"):], "@media (forced-colors: active)")
	if !found {
		t.Fatalf("no forced colours rules:\n%s", stylesheet)
	}
	for _, want := range []string{"forced-color-adjust: none;", "background-color: CanvasText;", ":is(a,a *):is(." + drawingClassPrefix, "::before {\n    background-color: LinkText;"} {
		if !strings.Contains(forced, want) {
			t.Errorf("forced colours rules lack %q:\n%s", want, forced)
		}
	}
}

// A drawing with colours of its own, a labelled drawing, and one holding a
// link keep their markup, without the mark.
func TestDrawingsAMaskWouldSpoilKeepTheirMarkup(t *testing.T) {
	multicoloured := `<svg viewBox="0 0 48 48" aria-hidden="true"><path fill="#4CAF50" d="M40 12H8v28h32z"></path><path fill="currentColor" d="M4 4h40v4H4z"></path><path fill="#FFC107" d="M4 44h40v-4H4z"></path></svg>`
	labelled := strings.Replace(drawn, `aria-hidden="true"`, `role="img" aria-label="Arrow"`, 1)
	linked := `<svg viewBox="0 0 24 24" aria-hidden="true"><a href="/x"><path d="M5 12h14"></path><path d="m12 5 7 7-7 7"></path><circle cx="12" cy="12" r="10"></circle></a></svg>`
	page := element.Div(
		marked(t, multicoloured, components.StylesheetDrawingInPlace),
		marked(t, labelled, components.StylesheetDrawingInPlace),
		marked(t, linked, components.StylesheetDrawingBeforeParent),
	).Element()
	stylesheet := drawFromStylesheet(page.GetNode())
	rendered := page.Render()

	if stylesheet != "" {
		t.Errorf("a drawing a mask would spoil is in the stylesheet:\n%s", stylesheet)
	}
	if strings.Count(rendered, "<svg") != 3 || strings.Contains(rendered, components.StylesheetDrawingAttribute) {
		t.Errorf("the drawings lost their markup or kept the mark:\n%s", rendered)
	}
	if !strings.Contains(rendered, `fill="#4CAF50"`) {
		t.Errorf("the multicoloured drawing lost its colours:\n%s", rendered)
	}
}

// A page links the rules of its frame's drawings and of its content's in
// its own two stylesheets, and its markup keeps only the classes.
func TestAPageDrawsItsMarkedDrawingsFromItsStylesheets(t *testing.T) {
	app := newApplication(Web(PageAt("/", PageComponent(func(*Page) components.IsComponent {
		return element.Div(
			element.Header(element.A(marked(t, drawn, components.StylesheetDrawingBeforeParent), element.Text("Home"))),
			element.Main(marked(t, drawn, components.StylesheetDrawingInPlace)),
		)
	}))))
	rendered := get(t, app.handler(), "/").Body.String()
	if strings.Contains(rendered, "<svg") {
		t.Errorf("a marked drawing is still in the page:\n%s", rendered)
	}
	if !strings.Contains(rendered, "class="+drawingBeforeClassPrefix) || !strings.Contains(rendered, "class="+drawingClassPrefix) {
		t.Errorf("the page lacks the drawings' classes:\n%s", rendered)
	}
	drawings := 0
	for _, address := range linkedAddresses(rendered) {
		sharedAssets.RLock()
		contents := string(sharedAssets.byAddress[address].contents)
		sharedAssets.RUnlock()
		if strings.Contains(contents, "--gomix-drawing:") {
			drawings++
		}
	}
	if drawings != 2 {
		t.Errorf("%d stylesheets draw the drawings, want the frame's and the content's:\n%s", drawings, rendered)
	}
}
