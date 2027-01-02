package gomix

import (
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
)

// drawn is an icon's markup, large enough to share.
const drawn = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" data-place="%s" aria-hidden="true"><path d="M5 12h14"></path><path d="m12 5 7 7-7 7"></path><circle cx="12" cy="12" r="10"></circle></svg>`

// drawing is the markup of the icon drawn, placed at place.
func drawing(t *testing.T, markup string, place string) *element.HtmlElement {
	t.Helper()
	svg, err := element.SvgString(strings.Replace(markup, "%s", place, 1))
	if err != nil {
		t.Fatal(err)
	}
	return svg.Element()
}

// spriteReference matches a reference to a drawing in a sprite file.
var spriteReference = regexp.MustCompile(`<use href="(` + sharedAssetFolder + spriteAsset.folder + `[0-9a-f]+\.svg)#(` + drawingIdPrefix + `[0-9a-f]+)">`)

// sharedSprite returns the contents of the shared sprite at address.
func sharedSprite(t *testing.T, address string) string {
	t.Helper()
	sharedAssets.RLock()
	defer sharedAssets.RUnlock()
	asset, found := sharedAssets.byAddress[address]
	if !found {
		t.Fatalf("no sprite at %s", address)
	}
	return string(asset.contents)
}

// Every drawing refers to its drawing in a shared sprite, keeping its own
// attributes, and a drawing shown twice is drawn once in the sprite.
func TestDrawingsAreDrawnFromASprite(t *testing.T) {
	page := element.Div(drawing(t, drawn, "first"), drawing(t, drawn, "second")).Element()
	shareDrawings(page.GetNode())
	rendered := page.Render()

	references := spriteReference.FindAllStringSubmatch(rendered, -1)
	if len(references) != 2 || references[0][0] != references[1][0] {
		t.Fatalf("the drawings do not refer to one drawing:\n%s", rendered)
	}
	if strings.Contains(rendered, "<path") {
		t.Errorf("a drawing is still in the page:\n%s", rendered)
	}
	for _, kept := range []string{`data-place="first"`, `data-place="second"`, `aria-hidden="true"`, `stroke="currentColor"`, `viewBox="0 0 24 24"`} {
		if !strings.Contains(rendered, kept) {
			t.Errorf("a drawing lost %s:\n%s", kept, rendered)
		}
	}
	sprite := sharedSprite(t, references[0][1])
	if strings.Count(sprite, `id="`+references[0][2]+`"`) != 1 || strings.Count(sprite, "<circle") != 1 {
		t.Errorf("the sprite does not draw the icon once:\n%s", sprite)
	}
	if !strings.HasPrefix(sprite, `<svg xmlns="`+svgNamespace+`"`) {
		t.Errorf("the sprite is not an SVG document:\n%s", sprite)
	}
}

// The drawings of the frame and of the main content are kept in two
// sprites, so pages with the same frame share its sprite; one drawn in both
// is drawn from the frame's.
func TestFrameAndContentHaveTheirOwnSprites(t *testing.T) {
	other := `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor"><path d="M4 4h16v16H4z"></path><path d="M8 8h8v8H8z"></path><path d="M1 1h22"></path><circle cx="12" cy="12" r="3"></circle></svg>`
	page := element.Div(
		element.Header(drawing(t, drawn, "header")),
		element.Main(drawing(t, drawn, "main"), drawing(t, other, "")),
	).Element()
	shareDrawings(page.GetNode())
	rendered := page.Render()

	references := spriteReference.FindAllStringSubmatch(rendered, -1)
	if len(references) != 3 {
		t.Fatalf("%d references, want 3:\n%s", len(references), rendered)
	}
	if references[0][0] != references[1][0] {
		t.Errorf("the icon in the main content is not drawn from the frame's sprite:\n%s", rendered)
	}
	if references[2][1] == references[0][1] {
		t.Errorf("the main content's own icon is in the frame's sprite:\n%s", rendered)
	}
	if strings.Contains(sharedSprite(t, references[2][1]), "M5 12h14") {
		t.Errorf("the main content's sprite draws the frame's icon again")
	}
}

// A drawing keeps its title and description in the page, where they name
// it to assistive technology, and its shapes move.
func TestTitlesStayInThePage(t *testing.T) {
	titled := strings.Replace(drawn, `aria-hidden="true">`, `role="img"><title>Next</title><desc>An arrow</desc>`, 1)
	page := element.Div(drawing(t, titled, "a")).Element()
	shareDrawings(page.GetNode())
	rendered := page.Render()
	if !strings.Contains(rendered, `<title>Next</title><desc>An arrow</desc><use href=`) || strings.Contains(rendered, "<path") {
		t.Errorf("the title did not stay beside the reference:\n%s", rendered)
	}
	if reference := spriteReference.FindStringSubmatch(rendered); reference == nil || strings.Contains(sharedSprite(t, reference[1]), "Next") {
		t.Errorf("the title moved to the sprite:\n%s", rendered)
	}
}

// Drawings whose parts the page may style or find, or that would not work
// from a sprite, and small ones stay where they are.
func TestSomeDrawingsStay(t *testing.T) {
	staying := map[string]string{
		"an id":         `<path id="arrow" d="M5 12h14"></path>`,
		"a class":       `<path class="arrow" d="M5 12h14"></path>`,
		"data":          `<circle data-part="range" cx="12" cy="12" r="10"></circle>`,
		"a style":       `<style>path{fill:red}</style>`,
		"a link":        `<a href="/next"><path d="M5 12h14"></path></a>`,
		"an image":      `<image href="picture.png" width="24" height="24"></image>`,
		"a gradient":    `<path fill="url(#shade)" d="M5 12h14"></path>`,
		"a deep title":  `<g><title>Arrow</title></g>`,
		"a foreign one": `<foreignObject width="24" height="24"></foreignObject>`,
	}
	for name, part := range staying {
		markup := strings.Replace(drawn, "<circle", part+"<circle", 1)
		page := element.Div(drawing(t, markup, "")).Element()
		shareDrawings(page.GetNode())
		if rendered := page.Render(); strings.Contains(rendered, "<use") {
			t.Errorf("a drawing with %s was shared:\n%s", name, rendered)
		}
	}
	small := element.Div(drawing(t, `<svg viewBox="0 0 8 8"><path d="M1 1h6"></path></svg>`, "")).Element()
	shareDrawings(small.GetNode())
	if rendered := small.Render(); strings.Contains(rendered, "<use") {
		t.Errorf("a small drawing was shared:\n%s", rendered)
	}
}

// A drawing whose width and height the page sets is a symbol in the sprite,
// holding its view box, and the page leaves the view box out.
func TestASizedDrawingKeepsItsViewBoxInTheSprite(t *testing.T) {
	sized := strings.Replace(drawn, `<svg viewBox="0 0 24 24"`, `<svg width="24" height="24" viewBox="0 0 24 24"`, 1)
	page := element.Div(drawing(t, sized, "sized"), drawing(t, drawn, "unsized")).Element()
	shareDrawings(page.GetNode())
	rendered := page.Render()

	if strings.Count(rendered, `viewBox="0 0 24 24"`) != 1 || !strings.Contains(rendered, `data-place="unsized" aria-hidden="true"`) {
		t.Errorf("want the view box only on the unsized drawing:\n%s", rendered)
	}
	references := spriteReference.FindAllStringSubmatch(rendered, -1)
	if len(references) != 2 || references[0][2] == references[1][2] {
		t.Fatalf("the sized and unsized drawings share a drawing:\n%s", rendered)
	}
	sprite := sharedSprite(t, references[0][1])
	if !strings.Contains(sprite, `<symbol id="`+references[0][2]+`" viewBox="0 0 24 24">`) {
		t.Errorf("the sized drawing is not a symbol with its view box:\n%s", sprite)
	}
	if !strings.Contains(sprite, `<g id="`+references[1][2]+`">`) {
		t.Errorf("the unsized drawing is not a group:\n%s", sprite)
	}
}
