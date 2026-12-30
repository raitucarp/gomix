package components

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

func TestExtractCSSKeepsExistingClass(t *testing.T) {
	div := element.Div().Element().Class("card").Style(styles.CSSProperty("color", "red"))
	ExtractCSS(Component(div))

	classes := strings.Fields(div.GetAttribute("class"))
	if len(classes) != 2 || classes[0] != "card" || !strings.HasPrefix(classes[1], "css-") {
		t.Errorf("class = %q, want the existing class and the generated one", div.GetAttribute("class"))
	}
}

func TestExtractCSSRuleOrder(t *testing.T) {
	div := element.Div().Element().Style(
		styles.CSSProperty("color", "red"),
		styles.Md(styles.CSSProperty("color", "blue")),
		styles.Sm(styles.CSSProperty("color", "green")),
	)
	css := ExtractCSS(Component(div))

	base := strings.Index(css, "color:red")
	sm := strings.Index(css, "color:green")
	md := strings.Index(css, "color:blue")
	if base < 0 || sm < 0 || md < 0 || !(base < sm && sm < md) {
		t.Errorf("want base, then sm, then md rules:\n%s", css)
	}
}

func TestExtractCSSWritesSharedClassOnce(t *testing.T) {
	red := func() *element.HtmlElement { return element.Span().Element().Style(styles.CSSProperty("color", "red")) }
	list := element.Div(red(), red(), red()).Element()
	css := ExtractCSS(Component(list))

	if count := strings.Count(css, "color:red"); count != 1 {
		t.Errorf("color:red appears %d times, want once:\n%s", count, css)
	}
}
