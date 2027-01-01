package formatnumber

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/i18n"
)

// A number without a locale is written with the separators of the page's
// language: by the server in a language it knows, and again by the
// browser in one it does not.
func TestNumberFollowsThePageLanguage(t *testing.T) {
	for _, test := range []struct {
		language i18n.Language
		want     []string
		refresh  bool
	}{
		{i18n.English, []string{">€1,999.99</data>"}, false},
		{i18n.German, []string{">1.999,99\u00a0€</data>"}, false},
		{i18n.French, []string{">1\u202f999,99\u00a0€</data>"}, false},
		{"pt", []string{">€\u00a01.999,99</data>"}, false},
		{i18n.Russian, []string{">€1,999.99</data>", `&#34;locale&#34;:&#34;ru&#34;`, `&#34;currency&#34;:&#34;EUR&#34;`}, true},
	} {
		html := Root(1999.99).Currency(Euro).Element().RenderIn(test.language)
		for _, want := range test.want {
			if !strings.Contains(html, want) {
				t.Errorf("%s number lacks %q:\n%s", test.language, want, html)
			}
		}
		if strings.Contains(html, "x-data") != test.refresh {
			t.Errorf("%s number is formatted again in the browser: %v, want %v", test.language, !test.refresh, test.refresh)
		}
		if strings.Contains(html, "data-gomix-localize") {
			t.Errorf("%s number keeps its localizer's mark", test.language)
		}
	}
}

// Refresh formats a number without a locale again in the page's language,
// and a chosen locale stays.
func TestRefreshAndChosenLocaleInThePageLanguage(t *testing.T) {
	refreshed := Root(0.25).Percent().Refresh().Element().RenderIn(i18n.German)
	if !strings.Contains(refreshed, ">25\u00a0%</data>") || !strings.Contains(refreshed, `&#34;locale&#34;:&#34;de&#34;`) {
		t.Errorf("refreshed number is not German:\n%s", refreshed)
	}
	chosen := Root(1234.5).Locale(German).Element().RenderIn(i18n.English)
	if !strings.Contains(chosen, ">1.234,5</data>") {
		t.Errorf("the chosen locale gave way to the page's:\n%s", chosen)
	}
	if Locale("de-AT").Served() != German || Locale("ko").Served() != English {
		t.Error("Served picks the wrong locale")
	}
}
