package theme

import (
	"strings"
	"testing"
)

func TestRawCSS_EmitsKeyframesAndIsDeterministic(t *testing.T) {
	want := Default.RawCSS()
	for range 20 {
		if got := Default.RawCSS(); got != want {
			t.Fatal("RawCSS output differs between calls")
		}
	}

	for _, name := range []string{"spin", "ping", "pulse", "bounce"} {
		if !strings.Contains(want, "@keyframes "+name+"{") {
			t.Errorf("missing @keyframes %s", name)
		}
	}
}

func TestVarKey_EmptyClassNamesNamespaceVariable(t *testing.T) {
	if got := Default.VarKey(Spacing, ""); got != "--spacing" {
		t.Errorf("expected --spacing, got %q", got)
	}
	if got := Default.VarKey(Radius, "lg"); got != "--radius-lg" {
		t.Errorf("expected --radius-lg, got %q", got)
	}
}

func TestConditionalTokens(t *testing.T) {
	th := CreateTheme("t",
		Variable(Custom, "surface", "white"),
		DarkVariable(Custom, "surface", "black"),
		ConditionalVariable("@supports (color: oklch(0 0 0))", Custom, "accent", "oklch(70% .1 200)"),
		ConditionalKeyframe(DarkMode, "glow", "to{opacity:1}"),
	)

	css := th.RawCSS()
	for _, want := range []string{
		":root{--surface:white}",
		"@media (prefers-color-scheme: dark){:root:not([data-color-scheme=light]){--surface:black}}",
		":root[data-color-scheme=dark]{--surface:black}",
		"@media (prefers-color-scheme: dark){@keyframes glow{to{opacity:1}}}",
		"@supports (color: oklch(0 0 0)){:root{--accent:oklch(70% .1 200)}}",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %q in:\n%s", want, css)
		}
	}
}

func TestExtend_DoesNotModifyBase(t *testing.T) {
	base := CreateTheme("base", Variable(Custom, "a", "1"))
	before := base.RawCSS()

	extended := Extend(base, Variable(Custom, "b", "2"), DarkVariable(Custom, "a", "0"))

	if base.RawCSS() != before {
		t.Error("Extend modified the base theme")
	}
	if css := extended.RawCSS(); !strings.Contains(css, "--b:2") || !strings.Contains(css, DarkMode) {
		t.Errorf("extended theme missing params: %s", css)
	}
}

func TestToCSSVariables_CustomWinsNameCollision(t *testing.T) {
	th := CreateTheme("t",
		Variable(Custom, "font-sans", "custom-stack"),
		FontSans("namespaced-stack"),
	)

	for range 20 {
		if css := th.RawCSS(); !strings.Contains(css, "--font-sans:custom-stack") ||
			strings.Contains(css, "namespaced-stack") {
			t.Fatalf("expected the Custom value to win: %s", css)
		}
	}
}
