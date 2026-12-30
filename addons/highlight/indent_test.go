package highlight

import (
	"strconv"
	"strings"
	"testing"
)

// A wrapped block tells each indented line how deep it is, so the line's
// continuation hangs under its own text.
func TestWrappedLinesCarryTheirIndentation(t *testing.T) {
	block := "<pre data-wrap><code class=\"language-go\">func main() {\n\t\tprintln(\"two tabs\")\n    println(\"four spaces\")\n\t  println(\"both\")\n\n}</code></pre>"
	page, css := render(t, parse(t, block), defaults())
	for _, want := range []string{
		`data-indent-tabs="2"`,
		`data-indent-spaces="4"`,
		`data-indent-tabs="1" data-indent-spaces="2"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
	if strings.Count(page, "data-indent-") != 4 {
		t.Errorf("want indentation only on the three indented lines:\n%s", page)
	}
	for _, want := range []string{"--gomix-syntax-hang", `[data-indent-tabs="2"]`, `[data-indent-spaces="4"]`} {
		if !strings.Contains(css, want) {
			t.Errorf("the stylesheet lacks %s", want)
		}
	}
}

// A block that scrolls sideways never wraps, so it needs no indentation.
func TestUnwrappedLinesCarryNoIndentation(t *testing.T) {
	page, _ := render(t, parse(t, "<pre><code class=\"language-go\">func main() {\n\tprintln(1)\n}</code></pre>"), defaults())
	if strings.Contains(page, "data-indent-") {
		t.Errorf("an unwrapped block marks its indentation:\n%s", page)
	}
}

// Indentation deeper than the stylesheet has rules for hangs at the
// deepest it has.
func TestIndentationIsCappedAtTheDeepestRule(t *testing.T) {
	tabs, spaces := indentOf([]segment{{text: strings.Repeat("\t", 20) + strings.Repeat(" ", 40) + "x"}})
	if tabs != maximumIndentTabs || spaces != maximumIndentSpaces {
		t.Errorf("indentOf gives %d tabs and %d spaces, want %d and %d", tabs, spaces, maximumIndentTabs, maximumIndentSpaces)
	}
	for _, want := range []string{
		`[data-indent-tabs="` + strconv.Itoa(maximumIndentTabs) + `"]`,
		`[data-indent-spaces="` + strconv.Itoa(maximumIndentSpaces) + `"]`,
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("highlight.css has no rule for %s", want)
		}
	}
}
