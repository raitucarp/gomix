package formatdate

import "github.com/raitucarp/gomix/i18n"

// timeUnit is a unit of Intl.RelativeTimeFormat.
type timeUnit string

const (
	unitSecond timeUnit = "second"
	unitMinute timeUnit = "minute"
	unitHour   timeUnit = "hour"
	unitDay    timeUnit = "day"
	unitWeek   timeUnit = "week"
	unitMonth  timeUnit = "month"
	unitYear   timeUnit = "year"
)

// relativeUnit is how a language writes a time some units away. The
// patterns hold the count as {0}; words are the words for a few units
// away, where the language has them.
type relativeUnit struct {
	future pluralForms
	past   pluralForms
	words  offsetWords
}

// offsetWords are a language's words for times a few units away, by how
// many: yesterday at -1, today at 0 and tomorrow at 1 day in English, and
// vorgestern at -2 and übermorgen at 2 days in German.
type offsetWords map[int64]string

// pluralForms are a pattern for each plural category a language takes:
// in 1 day and in 3 days in English; через 1 день, через 3 дня and через
// 5 дней in Russian.
type pluralForms map[i18n.PluralCategory]string

// forCount is the pattern language writes count with: that of the
// count's plural category, else the other form.
func (forms pluralForms) forCount(language i18n.Language, count int64) string {
	if pattern, found := forms[language.Plural(int(count))]; found {
		return pattern
	}
	return forms[i18n.PluralOther]
}
