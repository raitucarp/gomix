package datepicker

import "time"

// Preset is a date, or a range, offered as one button beside the
// calendar, such as "Today" or "Last 7 days". A single date picker uses
// Start only.
type Preset struct {
	Label string
	Start time.Time
	End   time.Time
}

// value is what choosing the preset sets: a date, or an interval.
func (preset Preset) value(isRange bool) string {
	if !isRange {
		return preset.Start.Format(isoLayout)
	}
	start, end := preset.Start, preset.End
	if end.Before(start) {
		start, end = end, start
	}
	return start.Format(isoLayout) + "/" + end.Format(isoLayout)
}
