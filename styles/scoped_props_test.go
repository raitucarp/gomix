package styles

import (
	"strings"
	"testing"
)

func TestChildScopedPropsTargetChildren(t *testing.T) {
	css := renderCSS(t, ".c", DivideY())
	if !strings.Contains(css, ":where(.c > :not(:last-child)){") {
		t.Errorf("divide must style the children:\n%s", css)
	}
	if strings.Contains(css, " | ") {
		t.Errorf("scope leaked into a property name:\n%s", css)
	}
}

func TestScopedPropsChainAfterTheirVariant(t *testing.T) {
	css := renderCSS(t, ".c", Md(DivideX()))
	if !strings.Contains(css, "@media (width >= 48rem){:where(.c > :not(:last-child)){") {
		t.Errorf("md divide must be inside the md media query:\n%s", css)
	}
}

func TestAtRuleScopedPropsUseBreakpoints(t *testing.T) {
	css := renderCSS(t, ".c", Container())
	assertOrder(t, css,
		".c{width:100%}",
		"@media (width >= 40rem){.c{max-width:40rem}}",
		"@media (width >= 96rem){.c{max-width:96rem}}",
	)
}
