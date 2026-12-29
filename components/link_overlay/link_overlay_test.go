package link_overlay

import (
	"strings"
	"testing"
)

func card() *BoxComponent {
	return Box(
		Root(Text("Release notes")).Href("/blog/release"),
		Root(Text("Author")).Href("/authors/ada"),
	)
}

func TestTheOverlayIsARealLinkInsideItsBox(t *testing.T) {
	html := card().Element().Render()
	for _, want := range []string{`class="gomix-link-overlay__box"`, `data-part="box"`, `<a class="gomix-link-overlay"`, `href="/blog/release"`} {
		if !strings.Contains(html, want) {
			t.Errorf("card lacks %s:\n%s", want, html)
		}
	}
	if html := card().Article().Element().Render(); !strings.HasPrefix(html, "<article ") {
		t.Errorf("Article did not render an article:\n%s", html)
	}
}

func TestExternalOpensSafelyInANewTab(t *testing.T) {
	html := Root(Text("Docs")).External().Element().Render()
	if !strings.Contains(html, `target="_blank"`) || !strings.Contains(html, `rel="noopener noreferrer"`) {
		t.Errorf("external overlay is unsafe:\n%s", html)
	}
}

func TestRecipeStretchesTheLinkAndLiftsOtherControls(t *testing.T) {
	checkRecipeCSS(t,
		`.gomix-link-overlay::before{content:"";cursor:pointer;inset:calc(var(--spacing) * 0);position:absolute;z-index:0}`,
		".gomix-link-overlay__box{position:relative}",
		`.gomix-link-overlay__box *:is(a[href]:not(.gomix-link-overlay)`,
		".gomix-link-overlay__box:has(.gomix-link-overlay:focus-visible)",
	)
}
