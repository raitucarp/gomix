package styles

import (
	"strings"
	"testing"
)

func TestParameterizedVariants(t *testing.T) {
	cases := []struct {
		prop ApplyProp
		want string
	}{
		{Has(SelectorParam("> img"), color("red")), ".c:has(> img){color:red}"},
		{Not(SelectorParam(":first-child"), color("red")), ".c:not(:first-child){color:red}"},
		{Is(SelectorParam(":disabled, [data-disabled]"), color("red")), ".c:is(:disabled, [data-disabled]){color:red}"},
		{Group(SelectorParam(":hover"), color("red")), ".c:is(:where(.group):hover *){color:red}"},
		{Data(SelectorParam(`state="open"`), color("red")), `.c[data-state="open"]{color:red}`},
		{Aria(SelectorParam(`current="page"`), color("red")), `.c[aria-current="page"]{color:red}`},
		{Nth(SelectorParam("3n+1"), color("red")), ".c:nth-child(3n+1){color:red}"},
		{Min(SelectorParam("30rem"), color("red")), "@media (width >= 30rem){.c{color:red}}"},
		{Supports(SelectorParam("display: grid"), color("red")), "@supports (display: grid){.c{color:red}}"},
	}
	for _, c := range cases {
		if css := renderCSS(t, ".c", c.prop); !strings.Contains(css, c.want) {
			t.Errorf("want %s in:\n%s", c.want, css)
		}
	}
}

func TestParameterizedVariantName(t *testing.T) {
	v := withParams(has, []selectorParam{{value: "> img"}})
	name := v.Name()
	if !strings.HasPrefix(name, "has-") || len(name) != len("has-")+8 {
		t.Errorf("name = %q, want has-<8 hex>", name)
	}
	if VariantNameOfAttr(name) != v {
		t.Errorf("name does not resolve back to the template")
	}
	if withParams(has, []selectorParam{{value: "> img"}}) != v {
		t.Errorf("same parameter must give the same variant")
	}
}

func TestMissingParameterEmitsNothing(t *testing.T) {
	for name, prop := range map[string]ApplyProp{
		"Has":  Has(color("red")),
		"Aria": Aria(color("red")),
		"Data": Data(color("red")),
		"Min":  Min(color("red")),
	} {
		if css := renderCSS(t, ".c", prop); css != "" {
			t.Errorf("%s without a parameter must emit nothing:\n%s", name, css)
		}
	}
}

func TestAriaAndDataChainWithOtherVariants(t *testing.T) {
	css := renderCSS(t, ".c",
		Dark(Aria(SelectorParam(`current="page"`), color("red"))),
		Hover(Data(SelectorParam("active"), color("blue"))),
	)
	for _, want := range []string{
		`@media (prefers-color-scheme: dark){.c[aria-current="page"]{color:red}}`,
		`@media (hover: hover){.c:hover[data-active]{color:blue}}`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("want %s in:\n%s", want, css)
		}
	}
	for _, placeholder := range []string{"...", "…"} {
		if strings.Contains(css, placeholder) {
			t.Errorf("unfilled placeholder %q in:\n%s", placeholder, css)
		}
	}
}
