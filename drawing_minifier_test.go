package gomix

import (
	"strings"
	"testing"
)

// A drawing in a page keeps only the quotes HTML needs, and an element
// closing itself after an unquoted value keeps its value whole.
func TestAnInlineDrawingLeavesOffTheQuotesHTMLDoesNotNeed(t *testing.T) {
	page := minifyPage(`<p><svg class="gomix-icon gomix-paint-1" aria-hidden="true" data-glyph=""><use href="/public/svg/a.svg#drawing-b"></use></svg><svg viewBox="0 0 24 24"><path d="M5 12h14" stroke-width="2"></path><text x="1">a &lt; b</text></svg></p>`)
	for _, want := range []string{
		`<svg class="gomix-icon gomix-paint-1" aria-hidden=true data-glyph>`,
		`<use href=/public/svg/a.svg#drawing-b />`,
		`<svg viewBox="0 0 24 24">`,
		`<path d="M5 12h14" stroke-width=2 />`,
		`<text x=1>a &lt; b</text>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s:\n%s", want, page)
		}
	}
}

// A sprite, a file of its own, is XML and keeps its quotes.
func TestASpriteKeepsItsQuotes(t *testing.T) {
	address := share(spriteAsset, `<svg xmlns="http://www.w3.org/2000/svg"><defs><g id="drawing-a"><path d="M5 12h14" stroke-width="2"></path></g></defs></svg>`)
	sprite := sharedSprite(t, address)
	if !strings.Contains(sprite, `id="drawing-a"`) || !strings.Contains(sprite, `stroke-width="2"`) {
		t.Errorf("the sprite lost its quotes:\n%s", sprite)
	}
}
