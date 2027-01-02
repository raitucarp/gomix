package scheduler

import "time"

// links are the addresses the toolbar and the days link to, worked out
// once, so the scheduler can be rendered again in the page's language
// without the function that writes them.
type links struct {
	address func(view View, date time.Time) string
	// byKey holds an address by linkKey.
	byKey map[string]string
}

// linkKey names the address of view at date.
func linkKey(view View, date time.Time) string {
	return string(view) + " " + date.Format(time.DateOnly)
}

// margin is how many days either side of a month its grid can show,
// whatever day the weeks start on.
const margin = 7

// collectLinks works out every address the scheduler can link to from
// view at date: the view before and after, the view at today, the other views, and
// every day the grid can show.
func collectLinks(address func(View, time.Time) string, view View, date, today time.Time) *links {
	collected := &links{address: address, byKey: map[string]string{}}
	add := func(view View, date time.Time) {
		collected.byKey[linkKey(view, date)] = address(view, date)
	}
	add(view, step(view, date, -1))
	add(view, step(view, date, 1))
	add(view, today)
	for _, other := range views {
		add(other, date)
	}
	first := startOfMonth(date).AddDate(0, 0, -margin)
	last := startOfMonth(date).AddDate(0, 1, margin)
	for day := first; day.Before(last); day = day.AddDate(0, 0, 1) {
		add(ViewDay, day)
	}
	return collected
}

// to returns the address of view at date, and whether there is one.
func (collected *links) to(view View, date time.Time) (string, bool) {
	if collected == nil {
		return "", false
	}
	address, found := collected.byKey[linkKey(view, date)]
	return address, found
}

// step moves date by count days, weeks or months, as view shows them.
func step(view View, date time.Time, count int) time.Time {
	switch view {
	case ViewDay:
		return date.AddDate(0, 0, count)
	case ViewMonth:
		return startOfMonth(date).AddDate(0, count, 0)
	}
	return date.AddDate(0, 0, 7*count)
}
