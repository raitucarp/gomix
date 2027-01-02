package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   24,
		Slug:    "background-jobs",
		Title:   "Background jobs",
		Summary: "Typed jobs that run away from the request that asks for them and retry when they fail, and tasks on typed schedules, both stopping cleanly with the server.",
		Content: jobs,
	})
}

func jobs() IsComponent {
	return Content(
		Headline("Background jobs"),
		Lead("Some work should not hold up the request that asks for it, such as sending an email or resizing a picture, and some comes round on the calendar, such as a nightly cleanup. Jobs and scheduled tasks run beside the server, start after it, and finish what they are doing before it stops."),

		Subheading("Jobs"),
		Paragraph("NewJob names a job and the function that does it, given a payload of its own type, so what is enqueued is checked when the program builds. A job that fails runs again, after a wait that doubles each time: Retries says how often, Backoff how long the first wait is, and Timeout how long one run may take. StopRetrying marks a failure no retry would mend."),
		CodeListing(jobsDefineSnippet),

		Subheading("Running jobs"),
		Paragraph("Jobs lets the app run them, JobWorkers says how many at once, four unless given, and Enqueue or EnqueueAfter asks for a run, from any context the app gave: a request's, a job's, a scheduled task's or a lifecycle hook's."),
		CodeListing(jobsAppSnippet),
		Bullets(
			"Workers start after the OnServerStart hooks, and stop before the OnServerShutdown hooks, so a job may use what those open and close.",
			"When the server stops, no new job starts, and the jobs under way finish within the shutdown's time; past it, their context ends.",
			"Each run is a span and a measurement of the app's telemetry, named after the job.",
			"A job that panics fails, and retries, like one that returns an error.",
		),

		Subheading("Queues"),
		Paragraph("Jobs wait in memory unless JobsStoredIn names a queue of your own, such as a table in your database, which keeps them when the process ends and lets several servers share the work. A queue needs three methods."),
		CodeListing(jobsQueueSnippet),

		Subheading("Schedules"),
		Paragraph("Scheduled runs a task each time its schedule comes. ScheduleEvery waits an interval after each run; Hourly, Daily, Weekly and Monthly start a calendar schedule, as a cron line does, in typed pieces: At, AtHours and AtMinutes set the times, InMonths the months, and In the time zone. A run still going when the next time comes skips it, and a task that needs retries enqueues a job."),
		CodeListing(jobsScheduleSnippet),
		Bullets(
			"A day must match both its weekdays and its days of the month.",
			"A month without the day, such as the 31st of April, is skipped.",
			"A clock turned back, as daylight saving ends, never sends the schedule backwards, though a time in the hour that repeats comes twice.",
		),
	)
}
