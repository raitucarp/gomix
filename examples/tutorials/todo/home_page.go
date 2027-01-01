package todo

// homePage writes the whole list as it stands: the server draws the
// starting state, and htmx changes it a part at a time afterwards.
func homePage(page *Page) IsComponent {
	return Stack(
		Heading(Text("Today")).Size2xl(),
		AddForm(""),
		Remaining(tasks.Left()),
		taskListView(tasks.Tasks()),
	).Gap(6)
}
