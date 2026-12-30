package formatdate

import (
	"fmt"
	"strings"
	"time"
)

// writePattern writes moment by a CLDR date pattern: letters stand for
// fields (y year, M month, d day, EEEE weekday, h and H hour, mm minute,
// ss second, a day period, z time zone), text in single quotes is written
// as it is, and anything else is written as it is.
func writePattern(pattern string, moment time.Time, locale calendar) string {
	var written strings.Builder
	runes := []rune(pattern)
	for index := 0; index < len(runes); {
		letter := runes[index]
		switch {
		case letter == '\'':
			end := index + 1
			for end < len(runes) && runes[end] != '\'' {
				end++
			}
			if end == index+1 {
				written.WriteRune('\'')
			} else {
				written.WriteString(string(runes[index+1 : end]))
			}
			index = end + 1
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
func field(letter rune, count int, moment time.Time, locale calendar) string {
	switch letter {
	case 'y':
		if count == 2 {
			return fmt.Sprintf("%02d", moment.Year()%100)
		}
		return fmt.Sprint(moment.Year())
	case 'M', 'L':
		switch count {
		case 1:
			return fmt.Sprint(int(moment.Month()))
		case 2:
			return fmt.Sprintf("%02d", int(moment.Month()))
		case 3:
			return locale.monthsShort[moment.Month()-1]
		}
		return locale.months[moment.Month()-1]
	case 'd':
		return padded(moment.Day(), count)
	case 'E':
		return locale.weekdays[moment.Weekday()]
	case 'H':
		return padded(moment.Hour(), count)
	case 'h':
		hour := moment.Hour() % 12
		if hour == 0 {
			hour = 12
		}
		return padded(hour, count)
	case 'm':
		return padded(moment.Minute(), count)
	case 's':
		return padded(moment.Second(), count)
	case 'a':
		if moment.Hour() < 12 {
			return locale.dayPeriods[0]
		}
		return locale.dayPeriods[1]
	case 'z':
		name, _ := moment.Zone()
		return name
	}
	return strings.Repeat(string(letter), count)
}

// padded writes number with at least count digits.
func padded(number int, count int) string {
	return fmt.Sprintf("%0*d", count, number)
}
