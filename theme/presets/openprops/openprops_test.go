package openprops_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/theme/presets/openprops"
	"github.com/raitucarp/gomix/value"
)

var _ value.Value = openprops.Gray5

func TestToken(t *testing.T) {
	if got := openprops.Gray5.Value(); got != "var(--gray-5)" {
		t.Errorf("Value: got %q", got)
	}
	if got := openprops.Size3.Name(); got != "--size-3" {
		t.Errorf("Name: got %q", got)
	}
	if got := openprops.MediaOSdark.Query(); got != "(prefers-color-scheme: dark)" {
		t.Errorf("Query: got %q", got)
	}
}

func TestTheme_RawCSS(t *testing.T) {
	css := openprops.Theme().RawCSS()

	for _, want := range []string{
		"--gray-5:#adb5bd",
		"--shadow-1:0 1px 2px -1px hsl(var(--shadow-color) / var(--shadow-strength-10))",
		"@keyframes fade-in{",
		"@media (prefers-color-scheme: dark){:root:not([data-color-scheme=light]){",
		":root[data-color-scheme=dark]{",
		"@supports (background: linear-gradient(to right in oklab, #000, #fff)){:root{",
		// aliases onto gomix's own variables
		"--fontweight-bold:var(--font-weight-7)",
		"--animate-spin:var(--animation-spin)",
		"--ease-out:var(--ease-out-3)",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %q", want)
		}
	}

	if regexp.MustCompile(`@(media|supports)[^{]*\(--`).MatchString(css) {
		t.Error("unexpanded custom media in output")
	}
}

func TestMediaQueriesAreExpanded(t *testing.T) {
	if got := openprops.MediaSmPhone.Query(); strings.Contains(got, "(--") {
		t.Errorf("nested custom media not expanded: %q", got)
	}
}

func TestParams_LayerWithoutAliases(t *testing.T) {
	layered := theme.Extend(theme.Default, openprops.Params()...)
	css := layered.RawCSS()

	if !strings.Contains(css, "--gray-5:#adb5bd") {
		t.Error("Open Props tokens missing from layered theme")
	}
	if strings.Contains(css, "--fontweight-bold:var(--font-weight-7)") {
		t.Error("Params must not include the aliases")
	}
	if theme.Default.RawCSS() == css {
		t.Error("layered theme equals the default theme")
	}
	if strings.Contains(theme.Default.RawCSS(), "--gray-5:") {
		t.Error("Extend modified theme.Default")
	}
}
