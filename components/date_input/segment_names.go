package dateinput

import (
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/i18n"
)

// segmentLabels name the segments for assistive technology.
var segmentLabels = map[string]i18n.Phrase{"day": messages.Messages.Day(), "month": messages.Messages.Month(), "year": messages.Messages.Year()}

// segmentPlaceholders are shown in empty segments, in the language the
// input is rendered in: dd, mm and yyyy in English, TT, MM and JJJJ in
// German.
var segmentPlaceholders = map[string]i18n.Phrase{
	"day": messages.Messages.DayPlaceholder(), "month": messages.Messages.MonthPlaceholder(), "year": messages.Messages.YearPlaceholder(),
}

// segmentMaximums are the highest values of the segments, before the
// month and year narrow the day.
var segmentMaximums = map[string]int{"day": 31, "month": 12, "year": 9999}
