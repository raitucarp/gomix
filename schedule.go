package gomix

import (
	"fmt"
	"time"
)

// Schedule says when a scheduled task runs next.
type Schedule interface {
	// Next is the first time after after the task runs, or the zero time
	// when it never runs again.
	Next(after time.Time) time.Time
}

// ScheduleEvery runs a task once interval has passed since its last run
// ended, the first interval after the server starts.
//
//	Scheduled("sweep uploads", ScheduleEvery(10*time.Minute), sweepUploads)
func ScheduleEvery(interval time.Duration) Schedule {
	if interval <= 0 {
		panic(fmt.Sprintf("gomix: ScheduleEvery(%s): the interval must be more than nothing", interval))
	}
	return intervalSchedule(interval)
}

// intervalSchedule runs a task once its interval has passed.
type intervalSchedule time.Duration

func (interval intervalSchedule) Next(after time.Time) time.Time {
	return after.Add(time.Duration(interval))
}

// CalendarSchedule runs a task at times on the calendar, like a cron
// line in typed pieces: the minutes, hours, days of the week and of the
// month, and months it runs in, in a time zone. Hourly, Daily, Weekly and
// Monthly start one; a day must match both its weekdays and its days of
// the month.
//
//	Daily().At(3, 30)                                 // 03:30 every day
//	Weekly(time.Monday, time.Thursday).At(9, 0)       // 09:00 Mondays and Thursdays
//	Hourly().AtMinutes(0, 30)                         // on the hour and the half hour
//	Monthly(1).At(6, 0).In(jakarta)                   // 06:00 on the 1st, Jakarta time
//	Daily().AtHours(9, 13, 17).InMonths(time.December) // three times a day in December
type CalendarSchedule struct {
	minutes  uint64 // bit m for minute m, 0–59
	hours    uint32 // bit h for hour h, 0–23
	days     uint32 // bit d for day d of the month, 1–31
	weekdays uint8  // bit w for time.Weekday w
	months   uint16 // bit m for time.Month m, 1–12
	location *time.Location
}

const (
	everyMinute  uint64 = 1<<60 - 1
	everyHour    uint32 = 1<<24 - 1
	everyDay     uint32 = (1<<32 - 1) &^ 1
	everyWeekday uint8  = 1<<7 - 1
	everyMonth   uint16 = (1<<13 - 1) &^ 1
)

// calendar is a schedule that runs at minutes and hours, every day.
func calendar(minutes uint64, hours uint32) *CalendarSchedule {
	return &CalendarSchedule{
		minutes: minutes, hours: hours,
		days: everyDay, weekdays: everyWeekday, months: everyMonth,
		location: time.Local,
	}
}

// Hourly runs a task on the hour, every hour; AtMinutes moves it.
func Hourly() *CalendarSchedule { return calendar(1, everyHour) }

// Daily runs a task at midnight, every day; At moves it.
func Daily() *CalendarSchedule { return calendar(1, 1) }

// Weekly runs a task at midnight on day, and on the more days given.
func Weekly(day time.Weekday, more ...time.Weekday) *CalendarSchedule {
	schedule := calendar(1, 1)
	schedule.weekdays = 0
	for _, weekday := range append([]time.Weekday{day}, more...) {
		if weekday < time.Sunday || weekday > time.Saturday {
			panic(fmt.Sprintf("gomix: Weekly(%d): no such weekday", weekday))
		}
		schedule.weekdays |= 1 << weekday
	}
	return schedule
}

// Monthly runs a task at midnight on day of the month, 1 to 31, and on
// the more days given; a month without the day, such as the 31st of
// April, is skipped.
func Monthly(day int, more ...int) *CalendarSchedule {
	schedule := calendar(1, 1)
	schedule.days = 0
	for _, monthDay := range append([]int{day}, more...) {
		schedule.days |= bit32("Monthly", monthDay, 1, 31)
	}
	return schedule
}

// At runs the task at hour and minute of the day, on a 24-hour clock.
func (schedule *CalendarSchedule) At(hour, minute int) *CalendarSchedule {
	schedule.hours = bit32("At", hour, 0, 23)
	schedule.minutes = bit64("At", minute, 0, 59)
	return schedule
}

// AtHours runs the task in each of hours, 0 to 23.
func (schedule *CalendarSchedule) AtHours(hours ...int) *CalendarSchedule {
	schedule.hours = 0
	for _, hour := range hours {
		schedule.hours |= bit32("AtHours", hour, 0, 23)
	}
	return schedule
}

// AtMinutes runs the task at each of minutes past the hour, 0 to 59.
func (schedule *CalendarSchedule) AtMinutes(minutes ...int) *CalendarSchedule {
	schedule.minutes = 0
	for _, minute := range minutes {
		schedule.minutes |= bit64("AtMinutes", minute, 0, 59)
	}
	return schedule
}

// InMonths runs the task only in months.
func (schedule *CalendarSchedule) InMonths(months ...time.Month) *CalendarSchedule {
	schedule.months = 0
	for _, month := range months {
		schedule.months |= uint16(bit32("InMonths", int(month), 1, 12))
	}
	return schedule
}

// In reads the schedule's times in location: the server's own time zone
// unless given.
func (schedule *CalendarSchedule) In(location *time.Location) *CalendarSchedule {
	schedule.location = location
	return schedule
}

// Next is the first minute after after that the schedule matches, or the
// zero time when none comes within five years, such as the 30th of
// February.
func (schedule *CalendarSchedule) Next(after time.Time) time.Time {
	moment := after.In(schedule.location)
	// The seconds are taken off the moment itself rather than by building
	// it again from its clock reading: in the hour a clock turned back
	// repeats, that reading names the first of the two times, and the
	// search would come back to a time already run.
	moment = moment.Add(-time.Duration(moment.Second())*time.Second - time.Duration(moment.Nanosecond()))
	moment = moment.Add(time.Minute)
	limit := after.AddDate(5, 0, 0)
	for !moment.After(limit) {
		year, month, day := moment.Date()
		hour, minute := moment.Hour(), moment.Minute()
		switch {
		case schedule.months&(1<<month) == 0:
			moment = forward(moment, time.Date(year, month+1, 1, 0, 0, 0, 0, schedule.location))
		case schedule.days&(1<<day) == 0 || schedule.weekdays&(1<<moment.Weekday()) == 0:
			moment = forward(moment, time.Date(year, month, day+1, 0, 0, 0, 0, schedule.location))
		case schedule.hours&(1<<hour) == 0:
			moment = forward(moment, time.Date(year, month, day, hour+1, 0, 0, 0, schedule.location))
		case schedule.minutes&(1<<minute) == 0:
			moment = moment.Add(time.Minute)
		default:
			return moment
		}
	}
	return time.Time{}
}

// forward is candidate when it is later than moment, and otherwise the
// minute after moment: a clock turned back, as daylight saving ends, must
// not send the search backwards.
func forward(moment, candidate time.Time) time.Time {
	if candidate.After(moment) {
		return candidate
	}
	return moment.Add(time.Minute)
}

// bit32 is the bit for value, which must lie between lowest and highest.
func bit32(method string, value, lowest, highest int) uint32 {
	if value < lowest || value > highest {
		panic(fmt.Sprintf("gomix: %s(%d): must lie between %d and %d", method, value, lowest, highest))
	}
	return 1 << value
}

// bit64 is the bit for value, which must lie between lowest and highest.
func bit64(method string, value, lowest, highest int) uint64 {
	if value < lowest || value > highest {
		panic(fmt.Sprintf("gomix: %s(%d): must lie between %d and %d", method, value, lowest, highest))
	}
	return 1 << value
}
