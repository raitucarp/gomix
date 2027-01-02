// Package scheduler renders a calendar of events with a day, a week and a
// month view, in the language of the page.
//
// Weekday and month names and the day weeks start on come from the
// page's language, as components/calendar writes them: a German page's
// weeks start on Monday. Dates and times are written with format_date,
// so they follow the page too. The server renders every view, and the
// toolbar's links move through the days, weeks and months and switch
// between views, so it needs no script.
//
//	scheduler.Root(
//		scheduler.Event("Stand-up", standUp, standUp.Add(15*time.Minute)),
//		scheduler.Event("Company holiday", holiday, holiday).AllDay(),
//	).ViewMonth().Date(today).Today(today).
//		LinkTo(func(view scheduler.View, date time.Time) string {
//			return "/calendar?view=" + string(view) + "&date=" + date.Format(time.DateOnly)
//		})
//
// ReadView and ReadDate read those links back on the server.
package scheduler

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
