package scheduler

import (
	"sort"
	"time"
)

// startOfDay is midnight of the day moment falls on, in location.
func startOfDay(moment time.Time, location *time.Location) time.Time {
	year, month, day := moment.In(location).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, location)
}

// startOfWeek is the first day of the week day falls in, for weeks that
// start on first.
func startOfWeek(day time.Time, first time.Weekday) time.Time {
	back := (int(day.Weekday()) - int(first) + 7) % 7
	return day.AddDate(0, 0, -back)
}

// startOfMonth is the first day of the month day falls in.
func startOfMonth(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, day.Location())
}

// days lists count days from first.
func days(first time.Time, count int) []time.Time {
	listed := make([]time.Time, count)
	for index := range count {
		listed[index] = first.AddDate(0, 0, index)
	}
	return listed
}

// on lists the indexes of the events that take place on day: all-day
// events first, then the others by their start.
func on(events []*EventComponent, day time.Time) []int {
	var found []int
	for index, event := range events {
		if event.occurs(day) {
			found = append(found, index)
		}
	}
	sort.SliceStable(found, func(left, right int) bool {
		first, second := events[found[left]], events[found[right]]
		if first.allDay != second.allDay {
			return first.allDay
		}
		return first.start.Before(second.start)
	})
	return found
}
