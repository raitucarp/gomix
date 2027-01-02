package calendar

import (
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// A calendar without a locale speaks the page's language: its month and
// weekday names, its patterns, its first day of the week and its digits.
func TestCalendarFollowsThePageLanguage(t *testing.T) {
	for _, test := range []struct {
		language i18n.Language
		first    string
		want     []string
	}{
		{i18n.English, "2026-03-01", []string{">March 2026</div>", `abbr="Sunday">Su</th>`, `aria-label="Thursday, 5 March 2026"`}},
		{i18n.German, "2026-02-23", []string{">März 2026</div>", `abbr="Montag">Mo</th>`, `aria-label="Donnerstag, 5. März 2026"`, "&#34;März&#34;"}},
		{i18n.Japanese, "2026-03-01", []string{">2026年3月</div>", `abbr="日曜日">日</th>`, `aria-label="2026年3月5日木曜日"`}},
		{i18n.Russian, "2026-02-23", []string{">март 2026 г.</div>", `aria-label="четверг, 5 марта 2026 г."`}},
		{i18n.Arabic, "2026-02-28", []string{">مارس 2026</div>", `abbr="السبت"`}},
		{i18n.Bengali, "2026-03-01", []string{">মার্চ ২০২৬</div>", `aria-label="বৃহস্পতিবার, ৫ মার্চ, ২০২৬"`, ">৫</button>", "&#34;digits&#34;:&#34;০১২৩৪৫৬৭৮৯&#34;"}},
		{i18n.Persian, "2026-02-28", []string{">مارس ۲۰۲۶</div>", ">۵</button>"}},
		{i18n.Marathi, "2026-03-01", []string{">मार्च २०२६</div>", ">५</button>"}},
		{i18n.Hindi, "2026-03-01", []string{">5</button>"}},
	} {
		html := march().DefaultValue(date(time.March, 5)).Element().RenderIn(test.language)
		if shown := shownDates(html); shown[0] != test.first {
			t.Errorf("%s calendar starts on %s, want %s", test.language, shown[0], test.first)
		}
		for _, want := range test.want {
			if !strings.Contains(html, want) {
				t.Errorf("%s calendar lacks %s", test.language, want)
			}
		}
		if strings.Contains(html, "data-gomix-localize") {
			t.Errorf("%s calendar keeps its localizer's mark", test.language)
		}
		if count := strings.Count(html, `<input type="hidden" name="departure" value="2026-03-05"/>`); count != 1 {
			t.Errorf("%s calendar submits %d dates", test.language, count)
		}
	}
}

// The options survive the calendar being rendered again in the page's
// language.
func TestCalendarKeepsItsOptionsInThePageLanguage(t *testing.T) {
	html := march().DefaultRange(date(time.March, 9), date(time.March, 12)).Min(date(time.March, 4)).
		DisabledWeekdays(time.Sunday).FirstDayOfWeek(time.Saturday).HideOutsideDays().SizeSm().Unsubmitted().
		Element().RenderIn(i18n.German)
	if shown := shownDates(html); shown[0] != "2026-02-28" {
		t.Errorf("calendar starts on %s, want the Saturday chosen", shown[0])
	}
	for _, want := range []string{`abbr="Samstag"`, `data-date="2026-03-09" aria-label="Montag, 9. März 2026"`, "data-range-start", "data-range-end",
		"data-hide-outside-days", `data-size="sm"`, `data-mode="range"`, `aria-multiselectable="true"`,
		`data-date="2026-03-03" aria-label="Dienstag, 3. März 2026" tabindex="-1" aria-disabled="true"`,
		`data-date="2026-03-08" aria-label="Sonntag, 8. März 2026" tabindex="-1" aria-disabled="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("German calendar lacks %s", want)
		}
	}
	if strings.Contains(html, `type="hidden"`) {
		t.Error("unsubmitted calendar submits in German")
	}
}

// A chosen locale stays whatever the page's language, and the closest
// lang names the language of a calendar inside it.
func TestChosenLocaleAndClosestLanguage(t *testing.T) {
	if html := march().Locale(German).Element().RenderIn(i18n.Japanese); !strings.Contains(html, ">März 2026</div>") {
		t.Error("the German calendar changed language")
	}
	box := element.Div(march().Element()).Element().Lang(element.LanguageCode(i18n.Indonesian))
	if html := box.RenderIn(i18n.English); !strings.Contains(html, ">Maret 2026</div>") {
		t.Error("the calendar ignores the lang around it")
	}
}

// ForLanguage picks the closest language gomix has a locale for.
func TestForLanguagePicksTheClosestLanguage(t *testing.T) {
	for _, test := range []struct {
		language i18n.Language
		march    string
		first    time.Weekday
	}{
		{"pt", "março", time.Sunday},
		{"en-AU", "March", time.Monday},
		{"zh-TW", "3", time.Sunday},
		{"de-AT", "März", time.Monday},
		{"xx", "March", time.Sunday},
	} {
		locale := ForLanguage(test.language)
		if locale.Months[2] != test.march || locale.FirstDayOfWeek != test.first {
			t.Errorf("%s has March %q starting on %s", test.language, locale.Months[2], locale.FirstDayOfWeek)
		}
	}
	if len(languageLocales) != len(i18n.Languages)+1 {
		t.Errorf("%d locales for %d languages and British English", len(languageLocales), len(i18n.Languages))
	}
}
