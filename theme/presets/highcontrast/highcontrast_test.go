package highcontrast_test

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/theme/presets/highcontrast"
)

func TestThemePushesScalesToTheirEnds(t *testing.T) {
	high := highcontrast.Theme()
	if high.Name() != highcontrast.Name {
		t.Errorf("theme is named %q, want %q", high.Name(), highcontrast.Name)
	}
	css := high.RawCSS()
	for _, want := range []string{
		"--color-gray-25:var(--color-white)",
		"--color-gray-500:var(--color-black)",
		"--color-gray-900:var(--color-black)",
		"--color-gray-dark-25:var(--color-black)",
		"--color-gray-dark-900:var(--color-white)",
		"--color-blue-700:var(--color-blue-950)",
		"--color-blue-dark-500:var(--color-blue-dark-950)",
		"--color-sky-900:var(--color-sky-950)",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("high-contrast theme lacks %s", want)
		}
	}
	if strings.Contains(css, "--color-yellow-700:var(") {
		t.Error("a bright scale's fill, which holds dark text, was darkened")
	}
	if theme.Default.Name() == highcontrast.Name || strings.Contains(theme.Default.RawCSS(), "--color-gray-500:var(--color-black)") {
		t.Error("the preset changed the default theme")
	}
}

func TestWhenPreferredAppliesOnlyWithMoreContrast(t *testing.T) {
	css := theme.Extend(theme.Default, highcontrast.WhenPreferred()...).RawCSS()
	at := strings.Index(css, highcontrast.PrefersMoreContrast+"{")
	if at < 0 {
		t.Fatalf("no %s block in:\n%.400s", highcontrast.PrefersMoreContrast, css)
	}
	if !strings.Contains(css[at:], "--color-gray-500:var(--color-black)") {
		t.Error("the preference block lacks the high-contrast colours")
	}
	if strings.Contains(css[:at], "--color-gray-500:var(--color-black)") {
		t.Error("high-contrast colours apply outside the preference block")
	}
}
