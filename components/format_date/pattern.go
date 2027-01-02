package formatdate

import (
	"strings"
	"time"
)

// writePattern writes moment by a CLDR date pattern: letters stand for
// fields (G era, y year, M and L month, d day, E and c weekday, h, H, K
// and k hour, m minute, s second, a and B day period, z time zone), text
// in single quotes is written as it is, two single quotes write one, and
// anything else is written as it is.
func writePattern(pattern string, moment time.Time, locale calendar) string {
	var written strings.Builder
	runes := []rune(pattern)
	for index := 0; index < len(runes); {
		letter := runes[index]
		switch {
		case letter == '\'':
			index++
			if index < len(runes) && runes[index] == '\'' {
				written.WriteRune('\'')
				index++
				continue
			}
			for index < len(runes) {
				if runes[index] == '\'' {
					if index+1 < len(runes) && runes[index+1] == '\'' {
						written.WriteRune('\'')
						index += 2
						continue
					}
					index++
					break
				}
				written.WriteRune(runes[index])
				index++
			}
		case letter >= 'a' && letter <= 'z' || letter >= 'A' && letter <= 'Z':
			count := 1
			for index+count < len(runes) && runes[index+count] == letter {
				count++
			}
			written.WriteString(field(letter, count, moment, locale))
			index += count
		default:
			written.WriteRune(letter)
			index++
		}
	}
	return written.String()
}

// field writes one field of a pattern: letter repeated count times.
// Numbers are written in the digits of the locale.
func field(letter rune, count int, moment time.Time, locale calendar) string {
	switch letter {
	case 'G':
		era := 1
		if moment.Year() <= 0 {
			era = 0
		}
		return byWidth(count, locale.eras.abbreviated[era], locale.eras.wide[era], locale.eras.narrow[era])
	case 'y':
		if count == 2 {
			return locale.number(moment.Year()%100, 2)
		}
		return locale.number(moment.Year(), count)
	case 'M', 'L':
		names := locale.months
		if letter == 'L' {
			names = locale.standaloneMonths
		}
		if count <= 2 {
			return locale.number(int(moment.Month()), count)
		}
		month := moment.Month() - 1
		return byWidth(count, names.abbreviated[month], names.wide[month], names.narrow[month])
	case 'd':
		return locale.number(moment.Day(), count)
	case 'E', 'c':
		names := locale.weekdays
		if letter == 'c' {
			names = locale.standaloneWeekdays
		}
		day := moment.Weekday()
		if count == 6 {
			return names.short[day]
		}
		return byWidth(count, names.abbreviated[day], names.wide[day], names.narrow[day])
	case 'H':
		return locale.number(moment.Hour(), count)
	case 'k':
		hour := moment.Hour()
		if hour == 0 {
			hour = 24
		}
		return locale.number(hour, count)
	case 'h':
		hour := moment.Hour() % 12
		if hour == 0 {
			hour = 12
		}
		return locale.number(hour, count)
	case 'K':
		return locale.number(moment.Hour()%12, count)
	case 'm':
		return locale.number(moment.Minute(), count)
	case 's':
		return locale.number(moment.Second(), count)
	case 'a':
		if moment.Hour() < 12 {
			return locale.dayPeriods[0]
		}
		return locale.dayPeriods[1]
	case 'B':
		return locale.flexibleDayPeriod(moment)
	case 'z':
		name, _ := moment.Zone()
		return name
	}
	return strings.Repeat(string(letter), count)
}

// byWidth picks a name by the count of its field's letter: up to three
// for the abbreviated name, four for the wide one and five for the narrow
// one.
func byWidth(count int, abbreviated string, wide string, narrow string) string {
	switch {
	case count <= 3:
		return abbreviated
	case count == 4:
		return wide
	}
	return narrow
}

// flexibleDayPeriod names the period of the day moment falls in, for a B
// field: noon at twelve exactly, where the locale has a word for it, else
// the period that holds the time. Like ICU, it never names midnight,
// whose day is ambiguous.
func (locale calendar) flexibleDayPeriod(moment time.Time) string {
	if locale.noon != "" && moment.Hour() == 12 && moment.Minute() == 0 && moment.Second() == 0 {
		return locale.noon
	}
	minute := moment.Hour()*60 + moment.Minute()
	for _, period := range locale.flexibleDayPeriods {
		if period.holds(minute) {
			return period.name
		}
	}
	return field('a', 1, moment, locale)
}
