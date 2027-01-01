package formatbyte

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/i18n"
)

// A size without a locale is written with the separators of the page's
// language: by the server in a language it knows, and again by the
// browser in one it does not.
func TestSizeFollowsThePageLanguage(t *testing.T) {
	for _, test := range []struct {
		language i18n.Language
		want     []string
		refresh  bool
	}{
		{i18n.English, []string{">1.5 KiB</data>"}, false},
		{i18n.German, []string{">1,5 KiB</data>"}, false},
		{i18n.Indonesian, []string{">1,5 KiB</data>"}, false},
		{i18n.Turkish, []string{">1.5 KiB</data>", `&#34;locale&#34;:&#34;tr&#34;`, `&#34;label&#34;:&#34;KiB&#34;`}, true},
	} {
		html := Root(1536).UnitSystem(UnitSystemBinary).Element().RenderIn(test.language)
		for _, want := range test.want {
			if !strings.Contains(html, want) {
				t.Errorf("%s size lacks %s:\n%s", test.language, want, html)
			}
		}
		if strings.Contains(html, "x-data") != test.refresh {
			t.Errorf("%s size is formatted again in the browser: %v, want %v", test.language, !test.refresh, test.refresh)
		}
		if strings.Contains(html, "data-gomix-localize") {
			t.Errorf("%s size keeps its localizer's mark", test.language)
		}
	}
}

// Refresh formats a size without a locale again in the page's language,
// and a chosen locale stays.
func TestRefreshAndChosenLocaleInThePageLanguage(t *testing.T) {
	refreshed := Root(1500).Refresh().Element().RenderIn(i18n.French)
	if !strings.Contains(refreshed, `&#34;locale&#34;:&#34;fr&#34;`) || !strings.Contains(refreshed, `&#34;unit&#34;:&#34;kilobyte&#34;`) {
		t.Errorf("refreshed size is not French:\n%s", refreshed)
	}
	chosen := Root(1536).UnitSystem(UnitSystemBinary).Locale(German).Element().RenderIn(i18n.English)
	if !strings.Contains(chosen, ">1,5 KiB</data>") {
		t.Errorf("the chosen locale gave way to the page's:\n%s", chosen)
	}
}
