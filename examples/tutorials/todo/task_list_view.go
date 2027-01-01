package todo

// taskListView is every task, under the identifier the add form appends
// to and the clear button replaces.
func taskListView(list []Task) IsComponent {
	items := make([]IsComponent, 0, len(list))
	for _, task := range list {
		items = append(items, TaskItem(task))
	}
	return Stack(items...).Gap(2).Component().Id(taskListAnchor)
}
