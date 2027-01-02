package formatdate

import (
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// launch is a Tuesday afternoon in UTC.
var launch = time.Date(2026, time.December, 29, 15, 4, 5, 0, time.UTC)

func TestFormatsLikeIntlDateTimeFormat(t *testing.T) {
	cases := []struct {
		date *RootComponent
		want string
	}{
		{Root(launch), "Dec 29, 2026"},
		{Root(launch).DateStyleFull(), "Tuesday, December 29, 2026"},
		{Root(launch).DateStyleLong(), "December 29, 2026"},
		{Root(launch).DateStyleShort(), "12/29/26"},
		{Root(launch).DateStyleShort().TimeStyleShort(), "12/29/26, 3:04\u202fPM"},
		{Root(launch).DateStyleLong().TimeStyleShort(), "December 29, 2026 at 3:04\u202fPM"},
		{Root(launch).DateStyleNone().TimeStyleMedium(), "3:04:05\u202fPM"},
		{Root(launch).DateStyleNone().TimeStyleLong(), "3:04:05\u202fPM UTC"},
		{Root(launch).LocaleBritishEnglish().DateStyleMedium(), "29 Dec 2026"},
		{Root(launch).LocaleBritishEnglish().DateStyleShort().TimeStyleShort(), "29/12/2026, 15:04"},
		{Root(launch).LocaleGerman().DateStyleFull(), "Dienstag, 29. Dezember 2026"},
		{Root(launch).LocaleGerman().DateStyleMedium(), "29.12.2026"},
		{Root(launch).LocaleFrench().DateStyleLong(), "29 décembre 2026"},
		{Root(launch).LocaleSpanish().DateStyleFull(), "martes, 29 de diciembre de 2026"},
		{Root(launch).LocaleBrazilianPortuguese().DateStyleMedium(), "29 de dez. de 2026"},
		{Root(launch).LocaleJapanese().DateStyleFull(), "2026年12月29日火曜日"},
		{Root(launch).LocaleIndonesian().DateStyleLong().TimeStyleShort(), "29 Desember 2026 pukul 15.04"},
		{Root(launch).Locale("de-CH").DateStyleLong(), "29. Dezember 2026"},
		{Root(launch).TimeZone(time.FixedZone("WIB", 7*3600)).DateStyleNone().TimeStyleLong(), "10:04:05\u202fPM WIB"},
	}
	for _, test := range cases {
		if got := test.date.String(); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}

func TestRelativeTimesLikeIntlRelativeTimeFormat(t *testing.T) {
	cases := []struct {
		date *RootComponent
		want string
	}{
		{Root(launch.Add(-3 * time.Hour)).RelativeTo(launch), "3 hours ago"},
		{Root(launch.Add(90 * time.Second)).RelativeTo(launch), "in 2 minutes"},
		{Root(launch.Add(-24 * time.Hour)).RelativeTo(launch), "yesterday"},
		{Root(launch.Add(-24 * time.Hour)).RelativeTo(launch).NumericAlways(), "1 day ago"},
		{Root(launch.Add(10 * 24 * time.Hour)).RelativeTo(launch), "next week"},
		{Root(launch.Add(10 * 24 * time.Hour)).RelativeTo(launch).NumericAlways(), "in 1 week"},
		{Root(launch.Add(-75 * 24 * time.Hour)).RelativeTo(launch), "2 months ago"},
		{Root(launch.Add(-360 * 24 * time.Hour)).RelativeTo(launch), "last year"},
		{Root(launch.Add(-5 * 365 * 24 * time.Hour)).RelativeTo(launch), "5 years ago"},
		{Root(launch).RelativeTo(launch), "now"},
		{Root(launch.Add(-3 * time.Hour)).RelativeTo(launch).LocaleGerman(), "vor 3 Stunden"},
		{Root(launch.Add(48 * time.Hour)).RelativeTo(launch).LocaleFrench(), "après-demain"},
		{Root(launch.Add(48 * time.Hour)).RelativeTo(launch).Numeric(NumericAlways).LocaleFrench(), "dans 2 jours"},
		{Root(launch.Add(-48 * time.Hour)).RelativeTo(launch).LocaleGerman(), "vorgestern"},
		{Root(launch.Add(72 * time.Hour)).RelativeTo(launch).LocaleFrench(), "dans 3 jours"},
		{Root(launch.Add(-time.Hour)).RelativeTo(launch).LocaleFrench(), "il y a 1 heure"},
		{Root(launch.Add(24 * time.Hour)).RelativeTo(launch).LocaleSpanish(), "mañana"},
		{Root(launch.Add(-3 * 24 * time.Hour)).RelativeTo(launch).LocaleJapanese(), "3 日前"},
		{Root(launch.Add(-3 * 24 * time.Hour)).RelativeTo(launch).LocaleIndonesian(), "3 hari yang lalu"},
	}
	for _, test := range cases {
		if got := test.date.String(); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}

func TestRendersATimeElementWithTheMachineValue(t *testing.T) {
	html := Root(launch).Element().Render()
	for _, want := range []string{"<time", `datetime="2026-12-29"`, `class="gomix-format-date"`, ">Dec 29, 2026</time>"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	timed := Root(launch).TimeStyleShort().Element().Render()
	if !strings.Contains(timed, `datetime="2026-12-29T15:04:05Z"`) {
		t.Errorf("a date with a time keeps the instant:\n%s", timed)
	}
	relative := Root(launch.Add(-time.Hour)).RelativeTo(launch).Element().Render()
	if !strings.Contains(relative, `title="Tuesday, December 29, 2026 at 2:04`) {
		t.Errorf("a relative time carries the full date as its title:\n%s", relative)
	}
}

func TestRefreshFormatsAgainInTheBrowser(t *testing.T) {
	html := Root(launch).DateStyleLong().LocaleGerman().Refresh().Element().Render()
	for _, want := range []string{`x-data="gomixFormatDate(`, `&#34;locale&#34;:&#34;de-DE&#34;`, `&#34;dateStyle&#34;:&#34;long&#34;`, `&#34;timeZone&#34;:&#34;UTC&#34;`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	reader := Root(launch).Relative().ReaderLocale().Element().Render()
	for _, want := range []string{`&#34;relative&#34;:true`, `&#34;numeric&#34;:&#34;auto&#34;`} {
		if !strings.Contains(reader, want) {
			t.Errorf("missing %s:\n%s", want, reader)
		}
	}
	if strings.Contains(reader, "locale") || strings.Contains(reader, "timeZone") {
		t.Errorf("reader locale leaves language and time zone to the browser:\n%s", reader)
	}
}

func TestShortcutsSetTheSameOptions(t *testing.T) {
	long := Root(launch).DateStyleFull().TimeStyleShort().LocaleJapanese().Element().Render()
	short := Root(launch).DateStyleFull().TimeStyleShort().LocaleJapanese().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	relativeLong := Root(launch).RelativeTo(launch).NumericAlways().Element().Render()
	relativeShort := Root(launch).RelativeTo(launch).NumericAlways().Element().Render()
	if relativeLong != relativeShort {
		t.Errorf("shortcuts differ from options:\n%s\n%s", relativeLong, relativeShort)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(theme.Default) {
		if strings.Contains(rule, ":;") || strings.Contains(rule, ":}") {
			t.Errorf("empty declaration in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, _ := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
		}
	}
}

func TestScriptDefinesTheBehaviour(t *testing.T) {
	if err := behavior.CheckScript(scripts, formatDateData); err != nil {
		t.Error(err)
	}
}
