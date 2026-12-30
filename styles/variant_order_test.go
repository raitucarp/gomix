package styles

import (
	"strings"
	"testing"
)

func TestBreakpointsAreMobileFirst(t *testing.T) {
	css := renderCSS(t, ".c",
		color("base"),
		TwoXl(color("2xl")), Lg(color("lg")), Sm(color("sm")), Xl(color("xl")), Md(color("md")),
	)
	assertOrder(t, css, "color:base", "color:sm", "color:md", "color:lg", "color:xl", "color:2xl")
}

func TestMaxBreakpointsWidestFirst(t *testing.T) {
	css := renderCSS(t, ".c", MaxSm(color("max-sm")), MaxLg(color("max-lg")), MaxMd(color("max-md")))
	assertOrder(t, css, "color:max-lg", "color:max-md", "color:max-sm")
}

func TestStatesBeforeBreakpointsAndChainsFollowTheirFirstPart(t *testing.T) {
	css := renderCSS(t, ".c", Md(color("md"), Hover(color("md-hover"))), Hover(color("hover")), color("base"))
	assertOrder(t, css, "color:base", "color:hover", "color:md}", "color:md-hover")
}

func assertOrder(t *testing.T, css string, parts ...string) {
	t.Helper()
	last := -1
	for _, p := range parts {
		i := strings.Index(css, p)
		if i < 0 {
			t.Fatalf("%q missing from:\n%s", p, css)
		}
		if i < last {
			t.Fatalf("%q is out of order in:\n%s", p, css)
		}
		last = i
	}
}

func TestNestedVariantsOrderByTheirConditionsNotTheirNesting(t *testing.T) {
	css := renderCSS(t, ".c",
		First(Md(color("first-md"))),
		Sm(First(color("sm-first"))),
		Lg(Hover(color("lg-hover"))),
		Hover(Md(color("hover-md"))),
	)
	assertOrder(t, css, "color:sm-first", "color:first-md", "color:lg-hover")
	assertOrder(t, css, "color:hover-md", "color:lg-hover")
}

func TestParameterizedVariantsOrderByTheirArguments(t *testing.T) {
	css := renderCSS(t, ".c",
		Data(SelectorParam("state=open"), color("open")),
		Data(SelectorParam("state=closed"), color("closed")),
		Data(SelectorParam("active"), color("active")),
	)
	assertOrder(t, css, "[data-active]", "[data-state=closed]", "[data-state=open]")
}
