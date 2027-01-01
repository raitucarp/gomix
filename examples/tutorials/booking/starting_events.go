package booking

import "time"

// office is the hall's box office, open for the coming events.
var office = startingOffice(time.Now())

// startingOffice opens a box office for three evenings after today, with
// some seats already booked so that one event is nearly full.
func startingOffice(today time.Time) *BoxOffice {
	evening := func(days int) time.Time {
		day := today.AddDate(0, 0, days)
		return time.Date(day.Year(), day.Month(), day.Day(), 19, 30, 0, 0, today.Location())
	}
	started := NewBoxOffice([]Event{
		{Slug: "river-songs", Title: "River songs", Summary: "A choir of forty sings the songs of the boatmen who worked this river.", Starts: evening(4), Seats: 120},
		{Slug: "night-sky", Title: "The night sky in winter", Summary: "An astronomer shows what to look for on a clear night, with a telescope on the terrace afterwards.", Starts: evening(9), Seats: 60},
		{Slug: "string-quartet", Title: "Candlelit string quartet", Summary: "Haydn and Debussy by candlelight, in the round.", Starts: evening(16), Seats: 40},
	})
	started.Book("string-quartet", Draft{Tier: standardTier, Seats: 36, Name: "Friends of the hall", Email: "friends@example.com"})
	started.Book("river-songs", Draft{Tier: concessionTier, Seats: 18, Name: "Riverside school", Email: "office@example.com"})
	return started
}
