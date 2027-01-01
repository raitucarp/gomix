package code_block

import (
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"strings"
	"testing"
)

const program = "package main\n\n// main greets.\nfunc main() {\n\tprintln(\"hello\", 42)\n}\n"

func TestHighlightsTokensWithTheirKinds(t *testing.T) {
	html := Root(program).LanguageGo().Element().Render()
	for _, want := range []string{
		`data-language="go"`,
		`<span class="gomix-code-block__keyword">package</span>`,
		`<span class="gomix-code-block__comment">// main greets.</span>`,
		`<span class="gomix-code-block__function">main</span>`,
		`<span class="gomix-code-block__string">&#34;hello&#34;</span>`,
		`<span class="gomix-code-block__number">42</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("code lacks %s:\n%s", want, html)
		}
	}
}

func TestOneLineElementPerLine(t *testing.T) {
	html := Root(program).LanguageGo().Element().Render()
	if count := strings.Count(html, "data-line="); count != 6 {
		t.Errorf("%d lines, want 6:\n%s", count, html)
	}
	if !strings.Contains(html, `data-line="2"></span>`) {
		t.Errorf("the empty line is missing:\n%s", html)
	}
}

func TestUnknownLanguageIsPlainText(t *testing.T) {
	html := Root("a <b>\nc").Language("no-such-language").Element().Render()
	if strings.Contains(html, "gomix-code-block__keyword") || !strings.Contains(html, "a &lt;b&gt;") || strings.Count(html, "data-line=") != 2 {
		t.Errorf("unexpected plain rendering:\n%s", html)
	}
}

func TestLineNumbersAndHighlightedLines(t *testing.T) {
	html := Root(program).LanguageGo().LineNumbers().HighlightLines(4, 5).Element().Render()
	if strings.Count(html, `gomix-code-block__line-number" aria-hidden="true"`) != 6 {
		t.Errorf("line numbers missing or not hidden:\n%s", html)
	}
	if strings.Count(html, "data-highlighted") != 2 || !strings.Contains(html, `data-line="4" data-highlighted`) {
		t.Errorf("lines 4 and 5 not highlighted:\n%s", html)
	}
}

func TestTitleAndCopyButton(t *testing.T) {
	html := Root(program).Title("main.go").CopyButton().Element().Render()
	for _, want := range []string{`data-part="header"`, ">main.go</span>", `type="button"`, `aria-label="Copy code"`, `data-copied-label="Copied"`, `role="status"`} {
		if !strings.Contains(html, want) {
			t.Errorf("block lacks %s:\n%s", want, html)
		}
	}
	if strings.Contains(html, "data-floating") {
		t.Errorf("copy button floats despite the header:\n%s", html)
	}
	if html := Root(program).CopyButton().Element().Render(); !strings.Contains(html, "data-floating") || strings.Contains(html, `data-part="header"`) {
		t.Errorf("copy button without a title should float:\n%s", html)
	}
}

func TestOptionsInAnyOrderRenderTheSame(t *testing.T) {
	first := Root(program).Title("main.go").LanguageGo().CopyButton().LineNumbers().Element().Render()
	second := Root(program).LineNumbers().CopyButton().LanguageGo().Title("main.go").Element().Render()
	if first != second {
		t.Errorf("option order changes the rendering:\n%s\n%s", first, second)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := Root(program).Language(LanguageGo).Variant(Outline).Size(SizeLg).Palette(ui.PaletteBlue).Element().Render()
	short := Root(program).LanguageGo().VariantOutline().SizeLarge().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
}

func TestCopyScriptIsRegisteredAndBundled(t *testing.T) {
	script, err := behavior.Script()
	if err != nil {
		t.Fatalf("Script: %v", err)
	}
	if !strings.Contains(script, "gomixCodeBlock") || !strings.Contains(script, "clipboard") {
		t.Errorf("bundle lacks the copy behaviour")
	}
	content, err := scripts.ReadFile("scripts/gomixCodeBlock.js")
	if err != nil || !strings.Contains(string(content), `data-part="copy-trigger"`) {
		t.Errorf("copy script does not target the copy trigger: %v", err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	checkRecipeCSS(t,
		".gomix-code-block__keyword{color:var(--gomix-ink-error)}",
		".gomix-code-block__line[data-highlighted]",
		".gomix-code-block__copy-trigger[data-floating]",
		`[data-wrap="true"]`,
	)
}

func TestWrapLinesReachesTheLines(t *testing.T) {
	html := Root(program).WrapLines().Element().Render()
	// The page copies the option from the root to the parts; lines, which
	// carry only their class, follow it through the content around them.
	if !strings.Contains(html, `data-part="root" data-variant="subtle" data-size="md" data-wrap="true"`) {
		t.Errorf("wrapped block lacks data-wrap:\n%s", html)
	}
	checkRecipeCSS(t, `:where([data-wrap="true"]) .gomix-code-block__line{overflow-wrap:anywhere}`)
}

func TestCopyStatusIsVisuallyHiddenWithValidCSS(t *testing.T) {
	checkRecipeCSS(t, ".gomix-code-block__copy-status{", "overflow:hidden")
}

// Code reads left to right on a page written right to left too.
func TestCodeReadsLeftToRight(t *testing.T) {
	if html := Root(program).LanguageGo().Element().Render(); !strings.Contains(html, `<pre dir="ltr"`) {
		t.Errorf("the code does not read left to right:\n%s", html)
	}
}
