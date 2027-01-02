package formatdate

import (
	"strings"
	"testing"
	"time"

	"github.com/raitucarp/gomix/i18n"
)

// Every language gomix speaks writes every unit, in a form for every
// whole count: the one its plural rules choose, else the other form, as
// Hebrew's many, which the Unicode CLDR has since merged into other.
func TestEveryLanguageWritesEveryUnit(t *testing.T) {
	if len(languageRelatives) != len(i18n.Languages) {
		t.Errorf("relative times in %d languages, want the %d gomix speaks", len(languageRelatives), len(i18n.Languages))
	}
	for _, language := range i18n.Languages {
		relative := relativeOf(Locale(language))
		if relative.language != language {
			t.Errorf("%s writes relative times as %s", language, relative.language)
			continue
		}
		for _, unit := range []timeUnit{unitSecond, unitMinute, unitHour, unitDay, unitWeek, unitMonth, unitYear} {
			forms, found := relative.units[unit]
			if !found {
				t.Errorf("%s lacks the %s", language, unit)
				continue
			}
			for count := range int64(1001) {
				if forms.future.forCount(language, count) == "" || forms.past.forCount(language, count) == "" {
					t.Errorf("%s has no form of the %s for %d", language, unit, count)
					break
				}
			}
		}
	}
}

// A relative time is written on the server in the page's language, in the
// form its plural rules choose, with its words for nearby times: the day
// before yesterday and the day after tomorrow too, where it has them.
func TestRelativeTimeIsWrittenInEveryLanguage(t *testing.T) {
	for _, test := range []struct {
		language i18n.Language
		offset   time.Duration
		want     string
	}{
		{i18n.Hungarian, -3 * 24 * time.Hour, "3 nappal ezelőtt"},
		{i18n.Hungarian, 2 * time.Hour, "2 óra múlva"},
		{i18n.Hungarian, -24 * time.Hour, "tegnap"},
		{i18n.Russian, -3 * 24 * time.Hour, "3 дня назад"},
		{i18n.Russian, -5 * 24 * time.Hour, "5 дней назад"},
		{i18n.Russian, 21 * time.Minute, "через 21 минуту"},
		{i18n.Polish, -2 * time.Hour, "2 godziny temu"},
		{i18n.Arabic, -2 * time.Hour, "قبل ساعتين"},
		{i18n.Arabic, -3 * time.Hour, "قبل 3 ساعات"},
		{i18n.Korean, 3 * time.Hour, "3시간 후"},
		{i18n.Swahili, -3 * 24 * time.Hour, "siku 3 zilizopita"},
		{"pt-PT", -3 * time.Hour, "há 3 horas"},
		{"es-MX", 24 * time.Hour, "mañana"},
		{i18n.German, 2 * 24 * time.Hour, "übermorgen"},
		{i18n.Japanese, -2 * 24 * time.Hour, "一昨日"},
		{i18n.Hindi, 2 * 24 * time.Hour, "परसों"},
		{i18n.English, 2 * 24 * time.Hour, "in 2 days"},
	} {
		html := Root(launch.Add(test.offset)).RelativeTo(launch).Element().RenderIn(test.language)
		if !strings.Contains(html, ">"+test.want+"</time>") {
			t.Errorf("%s relative time lacks %s:\n%s", test.language, test.want, html)
		}
	}
}
