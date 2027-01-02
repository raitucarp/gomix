package scheduler

import (
	"net/url"
	"slices"
	"time"
)

// View is how much of the calendar the scheduler shows at once.
type View string

// The views of a scheduler.
const (
	ViewDay   View = "day"
	ViewWeek  View = "week"
	ViewMonth View = "month"
)

// views are the views in the order the toolbar offers them.
var views = []View{ViewDay, ViewWeek, ViewMonth}

// The query parameters ReadView and ReadDate read.
const (
	parameterView = "view"
	parameterDate = "date"
)

// ReadView reads the view parameter of query, or fallback when it names
// none of the views.
func ReadView(query url.Values, fallback View) View {
	if view := View(query.Get(parameterView)); slices.Contains(views, view) {
		return view
	}
	return fallback
}

// ReadDate reads the date parameter of query, written as 2006-01-02, in
// location, or fallback when it is missing or does not read as a date.
func ReadDate(query url.Values, location *time.Location, fallback time.Time) time.Time {
	if date, err := time.ParseInLocation(time.DateOnly, query.Get(parameterDate), location); err == nil {
		return date
	}
	return fallback
}
