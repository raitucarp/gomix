package landing

// features shows what the product does, three to a row on wide screens
// and one under the other on a phone.
func features() IsComponent {
	return Section(
		H2(Text("Built for focus")).Element().Style(headingStyle...),
		Div(
			Feature(LuListChecks(), "One list", "Tasks from every project, sorted so the next step is always on top."),
			Feature(LuCalendarClock(), "Deadlines that warn you", "A gentle nudge two days before something is due, never a flood of alerts."),
			Feature(LuNotebookPen(), "Notes beside tasks", "Write down the context once, and find it again next to the task."),
			Feature(LuUsers(), "Shared projects", "Invite a colleague to a project and see who is doing what."),
			Feature(LuCloudOff(), "Works offline", "Keep working on a train; changes sync when you are back online."),
			Feature(LuShieldCheck(), "Private by design", "Your lists are encrypted, and never used to train anything."),
		).Element().Style(gridStyle...),
	).Element().Id("features").Style(sectionStyle...)
}

// Feature is one feature: its icon, its name and a sentence about it.
func Feature(icon IconsIsIcon, title string, description string) IsComponent {
	return Div(
		icon.Element().Style(featureIcon...),
		H3(Text(title)).Element().Style(featureTitle...),
		P(Text(description)).Element().Style(mutedText...),
	).Element().Style(featureStyle...)
}
