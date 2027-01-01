package stretched_link

import (
	"github.com/raitucarp/gomix/element"
	"strings"
	"testing"
)

func card() *BoxComponent {
	return Box(
		Root(element.Text("Release notes")).Href("/blog/release"),
		Root(element.Text("Author")).Href("/authors/ada"),
	)
}

func TestTheStretchedLinkIsARealLinkInsideItsBox(t *testing.T) {
	html := card().Element().Render()
	for _, want := range []string{`class="gomix-stretched-link__box"`, `data-part="box"`, `<a class="gomix-stretched-link"`, `href="/blog/release"`} {
		if !strings.Contains(html, want) {
			t.Errorf("card lacks %s:\n%s", want, html)
		}
	}
	if html := card().Article().Element().Render(); !strings.HasPrefix(html, "<article ") {
		t.Errorf("Article did not render an article:\n%s", html)
	}
}

func TestExternalOpensSafelyInANewTab(t *testing.T) {
	html := Root(element.Text("Docs")).External().Element().Render()
	if !strings.Contains(html, `target="_blank"`) || !strings.Contains(html, `rel="noopener noreferrer"`) {
		t.Errorf("external stretched link is unsafe:\n%s", html)
	}
}

func TestRecipeStretchesTheLinkAndLiftsOtherControls(t *testing.T) {
	checkRecipeCSS(t,
		`.gomix-stretched-link::before{content:"";cursor:pointer;inset:calc(var(--spacing) * 0);position:absolute;z-index:0}`,
		".gomix-stretched-link__box{position:relative}",
		`.gomix-stretched-link__box *:is(a[href]:not(.gomix-stretched-link)`,
		".gomix-stretched-link__box:has(.gomix-stretched-link:focus-visible)",
	)
}
