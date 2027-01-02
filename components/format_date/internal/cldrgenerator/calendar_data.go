package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// The styles of date, time and date-time patterns the generator keeps, in
// the order the generated code lists them.
var (
	dateStyles = []string{"full", "long", "medium", "short"}
	timeStyles = []string{"short", "medium", "long"}
)

// The keys of the CLDR's weekdays, Sunday first.
var weekdayKeys = [7]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// languageCalendar is how a language writes Gregorian dates, as the CLDR
// has it.
type languageCalendar struct {
	language           language
	months             monthNames
	standaloneMonths   monthNames
	weekdays           weekdayNames
	standaloneWeekdays weekdayNames
	dayPeriods         [2]string
	noon               string
	flexibleDayPeriods []flexibleDayPeriod
	eras               eraNames
	dates              map[string]string
	times              map[string]string
	joins              map[string]string
	digits             string
}

// monthNames are the month names in each width, January first.
type monthNames struct {
	wide, abbreviated, narrow [12]string
}

// weekdayNames are the weekday names in each width, Sunday first.
type weekdayNames struct {
	wide, abbreviated, short, narrow [7]string
}

// eraNames are the names of the era before and of the era of the common
// era, in each width.
type eraNames struct {
	wide, abbreviated, narrow [2]string
}

// flexibleDayPeriod is a period of the day a pattern's B field names, such
// as 下午 in Traditional Chinese, from a minute of the day until another.
type flexibleDayPeriod struct {
	name         string
	from, before int
}

// gregorianFile is the part of a ca-gregorian.json file the generator
// reads.
type gregorianFile struct {
	Main map[string]struct {
		Dates struct {
			Calendars struct {
				Gregorian struct {
					Months                map[string]map[string]map[string]string `json:"months"`
					Days                  map[string]map[string]map[string]string `json:"days"`
					DayPeriods            map[string]map[string]map[string]string `json:"dayPeriods"`
					Eras                  map[string]map[string]string            `json:"eras"`
					DateFormats           map[string]any                          `json:"dateFormats"`
					TimeFormats           map[string]any                          `json:"timeFormats"`
					DateTimeFormats       map[string]any                          `json:"dateTimeFormats"`
					DateTimeFormatsAtTime map[string]map[string]string            `json:"dateTimeFormats-atTime"`
				} `json:"gregorian"`
			} `json:"calendars"`
		} `json:"dates"`
	} `json:"main"`
}

// numbersFile is the part of a numbers.json file the generator reads.
type numbersFile struct {
	Main map[string]struct {
		Numbers struct {
			DefaultNumberingSystem string `json:"defaultNumberingSystem"`
		} `json:"numbers"`
	} `json:"main"`
}

// numberingSystemsFile is the part of the numberingSystems.json file the
// generator reads.
type numberingSystemsFile struct {
	Supplemental struct {
		NumberingSystems map[string]struct {
			Digits string `json:"_digits"`
		} `json:"numberingSystems"`
	} `json:"supplemental"`
}

// dayPeriodsFile is the part of the dayPeriods.json file the generator
// reads.
type dayPeriodsFile struct {
	Supplemental struct {
		RuleSets map[string]map[string]struct {
			From   string `json:"_from"`
			Before string `json:"_before"`
			At     string `json:"_at"`
		} `json:"dayPeriodRuleSet"`
	} `json:"supplemental"`
}

// readCalendar reads how language writes Gregorian dates.
func readCalendar(source *cldrSource, language language) (languageCalendar, error) {
	var file gregorianFile
	if err := source.read("cldr-dates-full/main/"+language.cldr+"/ca-gregorian.json", &file); err != nil {
		return languageCalendar{}, err
	}
	gregorian := file.Main[language.cldr].Dates.Calendars.Gregorian
	calendar := languageCalendar{language: language}
	calendar.months = readMonths(gregorian.Months["format"])
	calendar.standaloneMonths = readMonths(gregorian.Months["stand-alone"])
	calendar.weekdays = readWeekdays(gregorian.Days["format"])
	calendar.standaloneWeekdays = readWeekdays(gregorian.Days["stand-alone"])
	periods := gregorian.DayPeriods["format"]["abbreviated"]
	calendar.dayPeriods = [2]string{periods["am"], periods["pm"]}
	for width, key := range map[*[2]string]string{&calendar.eras.wide: "eraNames", &calendar.eras.abbreviated: "eraAbbr", &calendar.eras.narrow: "eraNarrow"} {
		*width = [2]string{gregorian.Eras[key]["0"], gregorian.Eras[key]["1"]}
	}
	calendar.dates = patterns(gregorian.DateFormats, dateStyles)
	calendar.times = patterns(gregorian.TimeFormats, timeStyles)
	calendar.joins = patterns(gregorian.DateTimeFormats, dateStyles)
	for style, join := range gregorian.DateTimeFormatsAtTime["standard"] {
		if _, kept := calendar.joins[style]; kept {
			calendar.joins[style] = join
		}
	}
	for style, join := range calendar.joins {
		calendar.joins[style] = unquote(join)
	}
	for _, pattern := range calendar.times {
		if hasField(pattern, 'B') {
			rules, noon, err := readFlexibleDayPeriods(source, language, periods)
			if err != nil {
				return languageCalendar{}, err
			}
			calendar.flexibleDayPeriods, calendar.noon = rules, noon
			break
		}
	}
	digits, err := readDigits(source, language)
	if err != nil {
		return languageCalendar{}, err
	}
	calendar.digits = digits
	return calendar, nil
}

// readMonths reads the month names of a context in each width.
func readMonths(widths map[string]map[string]string) monthNames {
	var names monthNames
	for month := range 12 {
		key := strconv.Itoa(month + 1)
		names.wide[month] = widths["wide"][key]
		names.abbreviated[month] = widths["abbreviated"][key]
		names.narrow[month] = widths["narrow"][key]
	}
	return names
}

// readWeekdays reads the weekday names of a context in each width.
func readWeekdays(widths map[string]map[string]string) weekdayNames {
	var names weekdayNames
	for day, key := range weekdayKeys {
		names.wide[day] = widths["wide"][key]
		names.abbreviated[day] = widths["abbreviated"][key]
		names.short[day] = widths["short"][key]
		names.narrow[day] = widths["narrow"][key]
	}
	return names
}

// patterns are the patterns of the given styles; a pattern is either a
// string or an object holding it as _value.
func patterns(formats map[string]any, styles []string) map[string]string {
	kept := map[string]string{}
	for _, style := range styles {
		switch pattern := formats[style].(type) {
		case string:
			kept[style] = pattern
		case map[string]any:
			if value, isText := pattern["_value"].(string); isText {
				kept[style] = value
			}
		}
	}
	return kept
}

// readDigits reads the digits of language's default numbering system,
// zero first.
func readDigits(source *cldrSource, language language) (string, error) {
	var numbers numbersFile
	if err := source.read("cldr-numbers-full/main/"+language.cldr+"/numbers.json", &numbers); err != nil {
		return "", err
	}
	system := numbers.Main[language.cldr].Numbers.DefaultNumberingSystem
	var systems numberingSystemsFile
	if err := source.read("cldr-core/supplemental/numberingSystems.json", &systems); err != nil {
		return "", err
	}
	digits := systems.Supplemental.NumberingSystems[system].Digits
	if len([]rune(digits)) != 10 {
		return "", fmt.Errorf("the numbering system %q has no ten digits", system)
	}
	return digits, nil
}

// readFlexibleDayPeriods reads the periods of the day language names in
// a B field, with their abbreviated names, and its word for noon. ICU
// never writes midnight, whose day is ambiguous, so it is left out.
func readFlexibleDayPeriods(source *cldrSource, language language, names map[string]string) ([]flexibleDayPeriod, string, error) {
	var file dayPeriodsFile
	if err := source.read("cldr-core/supplemental/dayPeriods.json", &file); err != nil {
		return nil, "", err
	}
	rules, found := file.Supplemental.RuleSets[strings.ReplaceAll(language.cldr, "-", "_")]
	if !found {
		base, _, _ := strings.Cut(language.cldr, "-")
		rules = file.Supplemental.RuleSets[base]
	}
	var periods []flexibleDayPeriod
	noon := ""
	for period, rule := range rules {
		switch {
		case period == "noon":
			noon = names[period]
		case rule.At != "":
		default:
			periods = append(periods, flexibleDayPeriod{name: names[period], from: minuteOfDay(rule.From), before: minuteOfDay(rule.Before)})
		}
	}
	sort.Slice(periods, func(first, second int) bool { return periods[first].from < periods[second].from })
	return periods, noon, nil
}

// minuteOfDay reads a time of day such as 13:00 as minutes since
// midnight.
func minuteOfDay(clock string) int {
	hours, minutes, _ := strings.Cut(clock, ":")
	hour, _ := strconv.Atoi(hours)
	minute, _ := strconv.Atoi(minutes)
	return hour*60 + minute
}

// hasField reports whether pattern has a field of letter outside quoted
// text.
func hasField(pattern string, letter rune) bool {
	quoted := false
	for _, character := range pattern {
		switch {
		case character == '\'':
			quoted = !quoted
		case character == letter && !quoted:
			return true
		}
	}
	return false
}

// unquote writes a date-time pattern's quoted text as it is: {1} 'at' {0}
// becomes {1} at {0}, and two quotes become one.
func unquote(pattern string) string {
	var written strings.Builder
	runes := []rune(pattern)
	for index := 0; index < len(runes); index++ {
		if runes[index] != '\'' {
			written.WriteRune(runes[index])
			continue
		}
		if index+1 < len(runes) && runes[index+1] == '\'' {
			written.WriteRune('\'')
			index++
		}
	}
	return written.String()
}
