package formatdate

import (
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/i18n"
)

// A date without a locale is written for the page's language: by the
// server in every language gomix speaks, and again by the browser in one
// it does not.
func TestDateFollowsThePageLanguage(t *testing.T) {
	for _, test := range []struct {
		language i18n.Language
		want     []string
		refresh  bool
	}{
		{i18n.English, []string{">Tuesday, December 29, 2026</time>"}, false},
		{i18n.German, []string{">Dienstag, 29. Dezember 2026</time>"}, false},
		{i18n.Japanese, []string{">2026年12月29日火曜日</time>"}, false},
		{"en-GB", []string{">Tuesday, 29 December 2026</time>"}, false},
		{i18n.Korean, []string{">2026년 12월 29일 화요일</time>"}, false},
		{i18n.Arabic, []string{">الثلاثاء، 29 ديسمبر 2026</time>"}, false},
		{i18n.Bengali, []string{">মঙ্গলবার, ২৯ ডিসেম্বর, ২০২৬</time>"}, false},
		{i18n.Persian, []string{">سه‌شنبه ۲۹ دسامبر ۲۰۲۶</time>"}, false},
		{"ka", []string{">Tuesday, December 29, 2026</time>", `&#34;locale&#34;:&#34;ka&#34;`, `&#34;dateStyle&#34;:&#34;full&#34;`}, true},
	} {
		html := Root(launch).DateStyleFull().Element().RenderIn(test.language)
		for _, want := range test.want {
			if !strings.Contains(html, want) {
				t.Errorf("%s date lacks %s:\n%s", test.language, want, html)
			}
		}
		if strings.Contains(html, "x-data") != test.refresh {
			t.Errorf("%s date is formatted again in the browser: %v, want %v", test.language, !test.refresh, test.refresh)
		}
		if strings.Contains(html, "data-gomix-localize") {
			t.Errorf("%s date keeps its localizer's mark", test.language)
		}
	}
}

// A relative time takes the page's language for its words and its title,
// and Refresh formats it again in the page's language.
func TestRelativeTimeAndRefreshFollowThePageLanguage(t *testing.T) {
	html := Root(launch.Add(-3 * time.Hour)).RelativeTo(launch).Refresh().Element().RenderIn(i18n.French)
	for _, want := range []string{">il y a 3 heures</time>", `title="mardi 29 décembre 2026 à 12:04"`, `&#34;locale&#34;:&#34;fr&#34;`, `&#34;relative&#34;:true`} {
		if !strings.Contains(html, want) {
			t.Errorf("French relative time lacks %s:\n%s", want, html)
		}
	}
	reader := Root(launch).ReaderLocale().Element().RenderIn(i18n.German)
	if !strings.Contains(reader, ">29.12.2026</time>") || strings.Contains(reader, "locale&#34;") {
		t.Errorf("reader's date is not German first, or names a locale:\n%s", reader)
	}
	chosen := Root(launch).LocaleSpanish().Element().RenderIn(i18n.German)
	if !strings.Contains(chosen, ">29 dic 2026</time>") {
		t.Errorf("the chosen locale gave way to the page's:\n%s", chosen)
	}
}
