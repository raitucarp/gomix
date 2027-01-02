package highlight

import (
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/styles"
)

func TestPunctuationInTheTextColourGetsNoSpan(t *testing.T) {
	chosen := defaults()
	Light(StyleGitHub)(&chosen)
	Dark(StyleGitHubDark)(&chosen)
	page, css := render(t, parse(t, `<pre><code class="language-go">f(x)</code></pre>`), chosen)

	if strings.Contains(page, "gomix-syntax__punctuation") || strings.Contains(css, "gomix-syntax__punctuation") {
		t.Errorf("punctuation drawn like plain text still has a span or a rule:\n%s\n%s", page, css)
	}
	if !strings.Contains(page, `<span class="gomix-syntax__name-function">f</span>(`) {
		t.Errorf("punctuation not left as plain text in its line:\n%s", page)
	}
	if !strings.Contains(page, `<span class="gomix-syntax__line">`) {
		t.Errorf("line span missing:\n%s", page)
	}
	// GitHub's light style leaves the text colour unset and paints plain
	// code in the colour of its punctuation, which becomes the block's ink.
	if !strings.Contains(css, ".gomix-syntax{--gomix-syntax-surface:#f7f7f7;--gomix-syntax-ink:#1f2328;") {
		t.Errorf("light ink not taken from the style's punctuation:\n%s", css)
	}
}

func TestPunctuationInItsOwnColourKeepsItsSpan(t *testing.T) {
	const name = "gomix-test-coloured-punctuation"
	styles.Register(chroma.MustNewStyle(name, chroma.StyleEntries{
		chroma.Text:        "#111111",
		chroma.Punctuation: "#aa0000",
	}))
	chosen := defaults()
	Both(StyleName(name))(&chosen)
	page, css := render(t, parse(t, `<pre><code class="language-go">f(x)</code></pre>`), chosen)

	if !strings.Contains(page, `<span class="gomix-syntax__punctuation">(</span>`) {
		t.Errorf("coloured punctuation lost its span:\n%s", page)
	}
	if !strings.Contains(css, ".gomix-syntax .gomix-syntax__punctuation{color:#aa0000") {
		t.Errorf("coloured punctuation has no rule:\n%s", css)
	}
}

func TestATokenPlainInOneModeOnlyKeepsItsSpan(t *testing.T) {
	const name = "gomix-test-bold-punctuation"
	styles.Register(chroma.MustNewStyle(name, chroma.StyleEntries{
		chroma.Punctuation: "bold",
	}))
	chosen := defaults()
	Light(StyleGitHub)(&chosen)
	Dark(StyleName(name))(&chosen)
	page, _ := render(t, parse(t, `<pre><code class="language-go">f(x)</code></pre>`), chosen)

	if !strings.Contains(page, `<span class="gomix-syntax__punctuation">(</span>`) {
		t.Errorf("punctuation bold in dark mode lost its span:\n%s", page)
	}
}
