package component

import "time"

func init() {
	Register(ComponentPage{
		Name:        "Scheduler",
		Summary:     "A calendar of events with a day, a week and a month view, in the language of the page.",
		AlsoKnownAs: []string{"Event calendar", "Agenda", "Big calendar"},
		Examples: []Demonstration{
			Demonstrate("Week", basicScheduler),
			Demonstrate("Month", monthScheduler),
			Demonstrate("Day", dayScheduler),
			Demonstrate("Moving through time", linkedScheduler),
			Demonstrate("Weeks starting on Monday", mondayScheduler),
		},
		Parts: []AnatomyPart{
			Anatomy("Scheduler", "div", "The scheduler; its id, set with Identifier, starts the ids of its parts."),
			Anatomy("toolbar", "div", "An h2 that names the days shown, links to the previous, current and next days, and the view switcher."),
			Anatomy("view", "table", "The week or the month as a table of days named by the toolbar's heading; the day view is a list."),
			Anatomy("SchedulerEvent", "li", "One event: its title, its time or all day, and what is below it in the day view; Link makes its title a link."),
		},
		Accessibility: []string{
			"The server renders every view, and the toolbar's links move through the days, weeks and months and switch between views, so the scheduler needs no script.",
			"Weekday and month names and the day weeks start on come from the page's language, as Calendar writes them; dates and times are written with FormatDate.",
			"The week and month are tables labelled by the toolbar's heading; each day's heading is read with the weekday's full name, and its events are a list.",
			"Today carries aria-current=date, and the current view's link aria-current=page, so both are said as well as drawn.",
		},
	})
}

// schedulerToday is the day the scheduler examples take as today.
var schedulerToday = time.Date(2027, time.January, 13, 0, 0, 0, 0, time.UTC)

// TeamEvents are the events the scheduler examples show.
func TeamEvents() []*SchedulerEventComponent {
	at := func(day int, hour int, minute int) time.Time {
		return time.Date(2027, time.January, day, hour, minute, 0, 0, time.UTC)
	}
	return []*SchedulerEventComponent{
		SchedulerEvent("Stand-up", at(11, 9, 0), at(11, 9, 15)),
		SchedulerEvent("Design review", at(12, 14, 0), at(12, 15, 30), Text("Room 4, or the video call.")).PaletteTeal(),
		SchedulerEvent("Stand-up", at(13, 9, 0), at(13, 9, 15)),
		SchedulerEvent("Release 1.0", at(13, 16, 0), at(13, 17, 0)).PaletteGreen().Link("/releases/1.0"),
		SchedulerEvent("Company offsite", at(14, 0, 0), at(15, 0, 0)).AllDay().PaletteOrange(),
		SchedulerEvent("Planning", at(19, 10, 0), at(19, 11, 0)).PaletteBlue(),
		SchedulerEvent("Support rota", at(25, 0, 0), at(27, 0, 0)).AllDay().PalettePink(),
	}
}

func basicScheduler() IsComponent {
	return Scheduler(TeamEvents()...).Identifier("team-week").Date(schedulerToday).Today(schedulerToday)
}

func monthScheduler() IsComponent {
	return Scheduler(TeamEvents()...).Identifier("team-month").ViewMonth().Date(schedulerToday).Today(schedulerToday)
}

func dayScheduler() IsComponent {
	return Scheduler(TeamEvents()...).Identifier("team-day").ViewDay().Date(schedulerToday).Today(schedulerToday)
}

func linkedScheduler() IsComponent {
	return Scheduler(TeamEvents()...).Identifier("team-linked").Date(schedulerToday).Today(schedulerToday).
		LinkTo(func(view SchedulerView, date time.Time) string {
			return "/calendar?view=" + string(view) + "&date=" + date.Format(time.DateOnly)
		})
}

func mondayScheduler() IsComponent {
	return Scheduler(TeamEvents()...).Identifier("team-monday").ViewMonth().Date(schedulerToday).Today(schedulerToday).
		FirstDayOfWeek(time.Monday)
}
