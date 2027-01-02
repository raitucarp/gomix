package gomix

import (
	"testing"
	"time"
)

func TestCalendarSchedulesFindTheirNextTime(t *testing.T) {
	jakarta := time.FixedZone("WIB", 7*60*60)
	// Saturday 2 January 2027, 10:15:30 UTC.
	after := time.Date(2027, time.January, 2, 10, 15, 30, 0, time.UTC)
	at := func(month time.Month, day, hour, minute int) time.Time {
		return time.Date(2027, month, day, hour, minute, 0, 0, time.UTC)
	}
	for _, test := range []struct {
		name     string
		schedule Schedule
		want     time.Time
	}{
		{"hourly", Hourly().In(time.UTC), at(time.January, 2, 11, 0)},
		{"half hours", Hourly().AtMinutes(0, 30).In(time.UTC), at(time.January, 2, 10, 30)},
		{"daily", Daily().At(3, 30).In(time.UTC), at(time.January, 3, 3, 30)},
		{"later today", Daily().At(18, 0).In(time.UTC), at(time.January, 2, 18, 0)},
		{"weekly", Weekly(time.Monday, time.Thursday).At(9, 0).In(time.UTC), at(time.January, 4, 9, 0)},
		{"monthly", Monthly(1, 15).In(time.UTC), at(time.January, 15, 0, 0)},
		{"31st", Monthly(31).At(12, 0).InMonths(time.February, time.April, time.May).In(time.UTC), at(time.May, 31, 12, 0)},
		{"several hours", Daily().AtHours(9, 13, 17).In(time.UTC), at(time.January, 2, 13, 0)},
		{"in months", Daily().InMonths(time.March).In(time.UTC), at(time.March, 1, 0, 0)},
		{"time zone", Daily().At(6, 0).In(jakarta), time.Date(2027, time.January, 3, 6, 0, 0, 0, jakarta)},
		{"every", ScheduleEvery(90 * time.Second), after.Add(90 * time.Second)},
	} {
		if got := test.schedule.Next(after); !got.Equal(test.want) {
			t.Errorf("%s: next is %s, want %s", test.name, got, test.want)
		}
	}
	if never := Monthly(30).InMonths(time.February).Next(after); !never.IsZero() {
		t.Errorf("the 30th of February came on %s", never)
	}
}

func TestCalendarSchedulesSurviveDaylightSaving(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no time zone data:", err)
	}
	// Clocks go back at 02:00 on 7 November 2027 and forward on 14 March.
	for _, after := range []time.Time{
		time.Date(2027, time.November, 7, 0, 30, 0, 0, newYork),
		time.Date(2027, time.March, 14, 0, 30, 0, 0, newYork),
	} {
		schedule := Hourly().AtMinutes(15).In(newYork)
		moment := after
		for range 6 {
			next := schedule.Next(moment)
			if !next.After(moment) || next.Minute() != 15 {
				t.Fatalf("after %s came %s", moment, next)
			}
			moment = next
		}
	}
}

func TestSchedulesRefuseTimesThatDoNotExist(t *testing.T) {
	for name, build := range map[string]func(){
		"hour 24":   func() { Daily().At(24, 0) },
		"minute 60": func() { Hourly().AtMinutes(60) },
		"day 0":     func() { Monthly(0) },
		"weekday 7": func() { Weekly(time.Weekday(7)) },
		"month 13":  func() { Daily().InMonths(time.Month(13)) },
		"no time":   func() { ScheduleEvery(0) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s was taken", name)
				}
			}()
			build()
		}()
	}
}
