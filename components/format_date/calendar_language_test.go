package formatdate

import (
	"testing"
	"time"

	"github.com/raitucarp/gomix/i18n"
)

// Every language gomix speaks writes every date: names in every width,
// patterns in every style and ten digits.
func TestEveryLanguageWritesEveryDate(t *testing.T) {
	if len(languageCalendars) != len(i18n.Languages)+1 {
		t.Errorf("dates in %d languages, want the %d gomix speaks and British English", len(languageCalendars), len(i18n.Languages))
	}
	for _, language := range append([]i18n.Language{i18n.Language(BritishEnglish)}, i18n.Languages...) {
		entry := calendarOf(Locale(language))
		if entry.language != language {
			t.Errorf("%s writes dates as %s", language, entry.language)
			continue
		}
		words := entry.calendar
		for _, names := range []monthNames{words.months, words.standaloneMonths} {
			for month := range 12 {
				if names.wide[month] == "" || names.abbreviated[month] == "" || names.narrow[month] == "" {
					t.Errorf("%s lacks a name of month %d", language, month+1)
				}
			}
		}
		for _, names := range []weekdayNames{words.weekdays, words.standaloneWeekdays} {
			for day := range 7 {
				if names.wide[day] == "" || names.abbreviated[day] == "" || names.short[day] == "" || names.narrow[day] == "" {
					t.Errorf("%s lacks a name of weekday %d", language, day)
				}
			}
		}
		for _, style := range []DateStyle{DateStyleFull, DateStyleLong, DateStyleMedium, DateStyleShort} {
			if words.dates[style] == "" || words.joins[style] == "" {
				t.Errorf("%s lacks the %s date or join", language, style)
			}
		}
		for _, style := range []TimeStyle{TimeStyleShort, TimeStyleMedium, TimeStyleLong} {
			if words.times[style] == "" {
				t.Errorf("%s lacks the %s time", language, style)
			}
		}
		if len([]rune(words.digits)) != 10 || words.eras.abbreviated[1] == "" || words.dayPeriods[1] == "" {
			t.Errorf("%s lacks its digits, eras or day periods", language)
		}
	}
}

// Dates are written in the digits of the language's default numbering
// system in the Unicode CLDR: Latin but in Bengali, Marathi and Persian.
func TestDatesAreWrittenInTheDefaultDigits(t *testing.T) {
	for _, test := range []struct {
		language i18n.Language
		want     string
	}{
		{i18n.Bengali, "২৯/১২/২৬"},
		{i18n.Marathi, "२९/१२/२६"},
		{i18n.Persian, "۲۰۲۶/۱۲/۲۹"},
		{i18n.Arabic, "29\u200f/12\u200f/2026"},
		{i18n.Hindi, "29/12/26"},
		{i18n.Urdu, "29/12/26"},
	} {
		if got := Root(launch).DateStyleShort().Locale(Locale(test.language)).String(); got != test.want {
			t.Errorf("%s short date is %q, want %q", test.language, got, test.want)
		}
	}
	if got := Root(launch.Add(-3 * 24 * time.Hour)).RelativeTo(launch).Locale(Locale(i18n.Bengali)).String(); got != "৩ দিন আগে" {
		t.Errorf("Bengali relative time is %q, want Bengali digits", got)
	}
}

// Traditional Chinese names the period of the day, as its patterns' B
// field asks.
func TestTraditionalChineseNamesThePeriodOfTheDay(t *testing.T) {
	for _, test := range []struct {
		hour, minute int
		want         string
	}{
		{2, 30, "凌晨2:30"},
		{9, 5, "上午9:05"},
		{12, 30, "中午12:30"},
		{15, 4, "下午3:04"},
		{21, 0, "晚上9:00"},
	} {
		moment := time.Date(2026, time.December, 29, test.hour, test.minute, 0, 0, time.UTC)
		if got := Root(moment).DateStyleNone().TimeStyleShort().Locale(Locale(i18n.ChineseTraditional)).String(); got != test.want {
			t.Errorf("at %02d:%02d got %q, want %q", test.hour, test.minute, got, test.want)
		}
	}
}

// Korean writes the period of the day in Korean, as the CLDR has it since
// 48.2 and as browsers write it.
func TestKoreanWritesThePeriodOfTheDayInKorean(t *testing.T) {
	for _, test := range []struct {
		hour int
		want string
	}{
		{9, "오전 9:13"},
		{21, "오후 9:13"},
	} {
		moment := time.Date(2027, time.January, 6, test.hour, 13, 0, 0, time.UTC)
		if got := Root(moment).DateStyleNone().TimeStyleShort().TimeZone(time.UTC).Locale(Locale(i18n.Korean)).String(); got != test.want {
			t.Errorf("at %02d:13 got %q, want %q", test.hour, got, test.want)
		}
	}
}

// Traditional Chinese puts a space between a date and its time.
func TestTraditionalChineseSpacesADateFromItsTime(t *testing.T) {
	moment := time.Date(2027, time.January, 6, 9, 13, 0, 0, time.UTC)
	want := "2027年1月6日 星期三 上午9:13"
	if got := Root(moment).DateStyleFull().TimeStyleShort().TimeZone(time.UTC).Locale(Locale(i18n.ChineseTraditional)).String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
