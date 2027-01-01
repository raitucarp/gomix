package todo

// clearFragment deletes the done tasks and answers with the list that is
// left, which replaces the whole list, and the count out of band.
func clearFragment(fragment *Fragment) IsComponent {
	tasks.ClearDone()
	return HtmlFragment(taskListView(tasks.Tasks()), remainingOutOfBand())
}
