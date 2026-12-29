package styles

import (
	"strings"
	"testing"
)

func TestParseVariant(t *testing.T) {
	cases := []struct {
		v        StyleVariant
		atRules  string
		selector string
	}{
		{defaultVar, "", "&"},
		{hover, "@media (hover: hover)", "&:hover"},
		{md, "@media (width >= 48rem)", "&"},
		{starting, "@starting-style", "&"},
		{marker, "", "&::marker, & *::marker"},
	}
	for _, c := range cases {
		spec, ok := parseVariant(c.v)
		if !ok {
			t.Fatalf("parseVariant(%q) failed", c.v)
		}
		if got := strings.Join(spec.atRules, " | "); got != c.atRules || spec.selector != c.selector {
			t.Errorf("parseVariant(%q) = %q, %q; want %q, %q", c.v, got, spec.selector, c.atRules, c.selector)
		}
	}
	if _, ok := parseVariant(has); ok {
		t.Errorf("has without a parameter must not parse")
	}
}

func TestComposeVariants(t *testing.T) {
	spec, ok := composeVariants([]StyleVariant{dark, hover, first})
	if !ok {
		t.Fatal("compose failed")
	}
	got := spec.wrap(spec.rule(".c", "color:red"))
	want := "@media (prefers-color-scheme: dark){@media (hover: hover){.c:hover:first-child{color:red}}}"
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestChainedSelectorsKeepEveryPart(t *testing.T) {
	css := renderCSS(t, ".c", Focus(First(color("red"))))
	if !strings.Contains(css, ".c:focus:first-child{color:red}") {
		t.Errorf("focus and first-child must both apply:\n%s", css)
	}
}

func TestSiblingVariantsAreNotChained(t *testing.T) {
	css := renderCSS(t, ".c", Dark(Focus(color("red")), Active(color("blue"))))
	if !strings.Contains(css, ".c:focus{color:red}") || !strings.Contains(css, ".c:active{color:blue}") {
		t.Errorf("missing sibling rules:\n%s", css)
	}
	if strings.Contains(css, ":focus:active") {
		t.Errorf("siblings chained together:\n%s", css)
	}
}

func TestRepeatedVariantsMerge(t *testing.T) {
	css := renderCSS(t, ".c", Focus(color("red")), Focus(CSSProperty("outline", "none")))
	if !strings.Contains(css, ".c:focus{color:red;outline:none}") {
		t.Errorf("repeated variant overwrote earlier props:\n%s", css)
	}
}

func TestDirectChildrenTargetsChildren(t *testing.T) {
	if css := renderCSS(t, ".c", DirectChildren(color("red"))); !strings.Contains(css, ".c > *{color:red}") {
		t.Errorf("got:\n%s", css)
	}
}
